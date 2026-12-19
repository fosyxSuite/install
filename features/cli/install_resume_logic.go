package cli

import (
	"fmt"
	"fosyxinstaller/features/installer"
	"strings"
)

// Werkwijzen van `app install`, bepaald door chooseInstallMode.
const (
	modeFresh          = "fresh"           // nieuwe installatie (met bevestiging)
	modeResume         = "resume"          // vervolgen/controleren, geen bevestiging nodig
	modeRestart        = "restart"         // eerst opruimen wat de vorige poging maakte, dan nieuw
	modeConfirmRestart = "confirm-restart" // opnieuw beginnen maar nog niet bevestigd
	modeNeedsYes       = "needs-yes"       // nieuwe installatie zonder --yes: weigeren
)

// chooseInstallMode kiest de werkwijze. hasPrev = er is een eerdere installatie voor
// deze host. Regels (in deze volgorde):
//   - restart && hasPrev: yes → modeRestart, anders modeConfirmRestart;
//   - !hasPrev (ook met restart: er is niets op te ruimen): yes → modeFresh, anders modeNeedsYes;
//   - hasPrev (zonder restart): modeResume, met of zonder yes.
func chooseInstallMode(hasPrev, restart, yes bool) string {
	if restart && hasPrev {
		if yes {
			return modeRestart
		}
		return modeConfirmRestart
	}
	if !hasPrev {
		if yes {
			return modeFresh
		}
		return modeNeedsYes
	}
	return modeResume
}

// coreURL is het adres waar de gebruiker inlogt. Is Domain een IP-adres, of is Domain
// leeg en IP gevuld, dan "https://" + dat IP (zonder /prefix, IPv6 tussen haken).
// Anders "https://" + Name + "." + Domain, beide getrimd (hoofdletters blijven); is
// Domain leeg, dan "https://" + Name.
func coreURL(cfg installConfig) string {
	name := strings.TrimSpace(cfg.Name)
	domain := strings.TrimSpace(cfg.Domain)
	if host, ok := hostForURL(domain); ok {
		return "https://" + host
	}
	if domain == "" {
		if host, ok := hostForURL(cfg.IP); ok {
			return "https://" + host
		}
		return "https://" + name
	}
	return "https://" + name + "." + domain
}

// stepStatusText is de statustekst van een stap: create-container met status done
// geeft "aangemaakt" (created); een stap met status done en een eigen tekst in
// msg["stepDone."+naam] (de automatische stappen) geeft die tekst; anders
// msg["stepStatus."+Status], en ontbreekt die, de ruwe Status.
func stepStatusText(step installer.StepResult, msg messages) string {
	if step.Name == installer.StepCreateContainer && step.Status == installer.StatusDone {
		return createdStatusText(msg)
	}
	if step.Status == installer.StatusDone {
		if text, ok := msg["stepDone."+step.Name]; ok {
			return text
		}
	}
	// Hersteld: bij status already_done heeft een eigen tekst in msg["stepSkipped."+naam] voorrang.
	if step.Status == installer.StatusAlreadyDone {
		if text, ok := msg["stepSkipped."+step.Name]; ok {
			return text
		}
	}
	if status, ok := msg["stepStatus."+step.Status]; ok {
		return status
	}
	return step.Status
}

// formatInstallSuccess maakt de stdout-tekst van een geslaagde run. Staat er een
// msg["choiceLine"] (automatische keuzes van een verse run), dan is dat de eerste regel.
// Dan één regel per
// stap in res.Steps, in volgorde: "- " + label + ": " + status, met label = msg["step."+naam]
// (ontbreekt die sleutel: de naam) en status = stepStatusText. Daarna de
// containerSummary-regel, maar alleen als die niet de "bestaat al"-samenvatting is
// terwijl er in deze run toch een andere stap uitgevoerd is; "aangemaakt en gestart"
// komt altijd mee. Dan:
//   - installer.AllAlreadyDone(res): msg["installAlready"], daarna fmt.Sprintf(msg["installURL"], url);
//   - anders: fmt.Sprintf(installDoneNamedText(msg), name) (alleen de containernaam,
//     geen VMID), daarna dezelfde URL-regel. De parameter vmid wordt niet meer getoond.
//
// Bevat res een geslaagde stap 'core', dan volgt na de URL-regel coreNotes(msg).
// Regels gescheiden door "\n"; de tekst eindigt met precies één "\n".
func formatInstallSuccess(res installer.RunResult, vmid int, name, url string, msg messages) string {
	var b strings.Builder
	if line := msg["choiceLine"]; line != "" {
		b.WriteString(line + "\n")
	}
	allDone := len(res.Steps) > 0
	for _, step := range res.Steps {
		label, ok := msg["step."+step.Name]
		if !ok {
			label = step.Name
		}
		b.WriteString("- " + label + ": " + stepStatusText(step, msg) + "\n")
		if step.Status != "already_done" {
			allDone = false
		}
	}
	// Hersteld: de "bestaat al"-samenvatting alleen als alle stappen al klaar waren (test eist exacte uitvoer bij hervatten).
	summary := containerSummary(res, msg)
	if allDone || !strings.Contains(summary, "overgeslagen") && !strings.Contains(summary, "already exists") {
		b.WriteString(summary)
	}
	if allDone {
		b.WriteString(msg["installAlready"] + "\n")
	} else {
		b.WriteString(fmt.Sprintf(installDoneNamedText(msg), name) + "\n")
	}
	b.WriteString(fmt.Sprintf(msg["installURL"], url) + "\n")
	if hasCoreStep(res) {
		b.WriteString(coreNotes(msg) + "\n")
	}
	return b.String()
}
