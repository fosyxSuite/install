package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
)

// autoWanted is waar bij de nepadapter als storage, bridge of name in de configuratie
// ontbreekt: dan kiest de installer zelf en loopt de automatische flow
// (template, netwerkcontrole en gezondheidscontrole als aparte stappen).
func autoWanted(kind string, cfg installConfig) bool {
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	return kind == adapters.AdapterFake && (blank(cfg.Storage) || blank(cfg.Bridge) || blank(cfg.Name))
}

// validateAutoConfig valideert zoals validateInstallConfig, maar storage, bridge en
// name zijn niet verplicht.
func validateAutoConfig(cfg installConfig) *configIssue {
	for _, f := range []*string{&cfg.Storage, &cfg.Bridge, &cfg.Name} {
		if strings.TrimSpace(*f) == "" {
			*f = "auto"
		}
	}
	return validateInstallConfig(cfg)
}

// autoPrepare haalt de hostfeiten op en kiest (installer.ResolveChoice). Bij een fout
// is er nog niets aangemaakt. Daarna staan de keuzes in r.cfg en r.spec (applyChoice).
func (r *installRun) autoPrepare(ctx context.Context, pm adapters.ProxmoxClient) error {
	api, ok := pm.(adapters.HostFactsAPI)
	if !ok {
		return errors.New("deze host levert geen gegevens voor automatisch kiezen; geef storage, bridge en name op in de configuratie")
	}
	facts, err := api.HostFacts(ctx)
	if err != nil {
		return fmt.Errorf("hostgegevens ophalen is mislukt: %w", err)
	}
	choice, err := installer.ResolveChoice(facts, r.cfg.Storage, r.cfg.Bridge, r.cfg.Name)
	if err != nil {
		return fmt.Errorf("%w\nEr is niets aangemaakt.", err)
	}
	if r.prev.VMID > 0 {
		choice.VMID = r.prev.VMID // een eerdere run bepaalde het ID al
	}
	r.tmplPresent = hasTemplate(facts.Templates, choice.Storage)
	r.applyChoice(choice)
	return nil
}

// applyChoice zet de keuzes in de configuratie (DHCP, geen vast IP) en de containerspec.
func (r *installRun) applyChoice(c installer.AutoChoice) {
	r.cfg.Storage, r.cfg.Bridge, r.cfg.Name = c.Storage, c.Bridge, c.Name
	r.cfg.DHCP, r.cfg.IP = true, ""
	r.spec = buildLXCSpec(r.cfg)
	r.spec.VMID = c.VMID
	r.spec.Template = installer.TemplateVolID(c.Storage)
	r.choice = &c
}

// hasTemplate is waar als het Debian 13-template op opslag storage staat.
func hasTemplate(have []string, storage string) bool {
	var onStorage []string
	for _, v := range have {
		if strings.HasPrefix(v, storage+":") {
			onStorage = append(onStorage, v)
		}
	}
	return !installer.NeedsTemplateDownload(onStorage)
}

// withAutoSteps zet de templatestap vooraan en de netwerkstap na start-container.
func (r *installRun) withAutoSteps(steps []installer.Step, pm adapters.ProxmoxClient) []installer.Step {
	if !r.auto {
		return steps
	}
	if chk, ok := pm.(adapters.NetworkChecker); ok {
		steps = installer.InsertAfter(steps, installer.StepStartContainer, installer.NewNetworkStep(chk, r.spec.Hostname))
	}
	api, _ := pm.(adapters.HostFactsAPI)
	tmpl := installer.NewTemplateStep(api, r.cfg.Storage, installer.TemplateFile, r.tmplPresent)
	return append([]installer.Step{tmpl}, steps...)
}

// setAutoMessages zet de teksten van de automatische stappen in msg en, bij een verse
// run, de keuzeregel (msg["choiceLine"]).
func setAutoMessages(msg messages, c installer.AutoChoice, present, announce bool) {
	english := msg["stepStatus.done"] == "done"
	labels := map[string]string{"template": "template downloaden", "network": "netwerk controleren", "health": "gezondheidscontrole"}
	skipped, rolled := "overgeslagen (al aanwezig)", "teruggedraaid: "
	if english {
		labels = map[string]string{"template": "download template", "network": "check network", "health": "health check"}
		skipped, rolled = "skipped (already present)", "rolled back: "
	}
	for name, label := range labels {
		msg["step."+name] = label
	}
	msg["stepDone.template"] = "aangemaakt"
	if english {
		msg["stepDone.template"] = "created"
	}
	if present {
		msg["stepDone.template"] = skipped
	}
	msg["rolledBackPrefix"] = rolled
	if announce {
		msg["choiceLine"] = installer.FormatChoiceLine(c)
	}
}

// rolledBackLines geeft per teruggedraaide stap een regel ("\nteruggedraaid: <label>"),
// in omgekeerde volgorde van uitvoering. Zonder msg["rolledBackPrefix"] (geen
// automatische flow) geeft hij niets.
func rolledBackLines(res installer.RunResult, msg messages) string {
	if msg["rolledBackPrefix"] == "" {
		return ""
	}
	var b strings.Builder
	for i := len(res.Steps) - 1; i >= 0; i-- {
		s := res.Steps[i]
		if s.Status != installer.StatusRolledBack {
			continue
		}
		label, ok := msg["step."+s.Name]
		if !ok {
			label = s.Name
		}
		b.WriteString("\n" + msg["rolledBackPrefix"] + label)
	}
	return b.String()
}
