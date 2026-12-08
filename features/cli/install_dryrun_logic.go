package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/installer"
	"sort"
	"strings"
)

// decodeDryRunConfig leest install.json (plat formaat) met de sleutels host, storage, bridge, dhcp, ip,
// gateway, name, domain en admin_user. Ontbrekende sleutels blijven leeg; onbekende sleutels worden genegeerd.
// Ook het bestaande geneste formaat {"admin":{"username":"x"}} geldt als admin_user als admin_user ontbreekt.
// Fout (errors.New met leesbare Nederlandse tekst, bv. "geen geldige JSON: ...") bij ongeldige JSON, een
// niet-object, of een sleutel met het verkeerde type (benoem de sleutel).
func decodeDryRunConfig(data []byte) (dryRunConfig, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return dryRunConfig{}, fmt.Errorf("geen geldige JSON: %v", err)
	}
	if raw == nil {
		return dryRunConfig{}, errors.New("geen geldige JSON: verwacht een object")
	}

	var cfg dryRunConfig
	text := func(obj map[string]json.RawMessage, key string, dst *string) error {
		v, ok := obj[key]
		if !ok {
			return nil
		}
		if err := json.Unmarshal(v, dst); err != nil {
			return fmt.Errorf("sleutel %q moet tekst zijn", key)
		}
		return nil
	}

	fields := []struct {
		key string
		dst *string
	}{
		{"host", &cfg.Host},
		{"storage", &cfg.Storage},
		{"bridge", &cfg.Bridge},
		{"ip", &cfg.IP},
		{"gateway", &cfg.Gateway},
		{"name", &cfg.Name},
		{"domain", &cfg.Domain},
	}
	for _, f := range fields {
		if err := text(raw, f.key, f.dst); err != nil {
			return dryRunConfig{}, err
		}
	}

	if v, ok := raw["dhcp"]; ok {
		if err := json.Unmarshal(v, &cfg.DHCP); err != nil {
			return dryRunConfig{}, errors.New(`sleutel "dhcp" moet true of false zijn`)
		}
	}

	if _, ok := raw["admin_user"]; ok {
		if err := text(raw, "admin_user", &cfg.AdminUser); err != nil {
			return dryRunConfig{}, err
		}
	} else if v, ok := raw["admin"]; ok {
		var admin map[string]json.RawMessage
		if err := json.Unmarshal(v, &admin); err != nil {
			return dryRunConfig{}, errors.New(`sleutel "admin" moet een object zijn`)
		}
		if err := text(admin, "username", &cfg.AdminUser); err != nil {
			return dryRunConfig{}, errors.New(`sleutel "admin.username" moet tekst zijn`)
		}
	}

	return cfg, nil
}

// mergeDryRunConfig voegt bestand en vlaggen samen: een veld uit flags wint alleen als de bijbehorende vlag
// expliciet is gezet (explicit bevat de vlagnamen host, storage, bridge, ip, gateway, name, domain, dhcp, admin);
// anders geldt het bestand. Een lege expliciete waarde telt ook (de vlag wint). AdminUser hoort bij vlag "admin".
func mergeDryRunConfig(file, flags dryRunConfig, explicit map[string]bool) dryRunConfig {
	out := file
	if explicit["host"] {
		out.Host = flags.Host
	}
	if explicit["storage"] {
		out.Storage = flags.Storage
	}
	if explicit["bridge"] {
		out.Bridge = flags.Bridge
	}
	if explicit["dhcp"] {
		out.DHCP = flags.DHCP
	}
	if explicit["ip"] {
		out.IP = flags.IP
	}
	if explicit["gateway"] {
		out.Gateway = flags.Gateway
	}
	if explicit["name"] {
		out.Name = flags.Name
	}
	if explicit["domain"] {
		out.Domain = flags.Domain
	}
	if explicit["admin"] {
		out.AdminUser = flags.AdminUser
	}
	return out
}

// dryRunKeuzes zet de keuzes om naar installer.DryRunKeuzes (Opslag=Storage, Naam=Name, Domein=Domain,
// Beheerder=AdminUser; geen geheimen: Wachtwoord, Token en Sleutel blijven leeg). Bij DHCP is IP leeg.
func dryRunKeuzes(cfg dryRunConfig) installer.DryRunKeuzes {
	ip := cfg.IP
	if cfg.DHCP {
		ip = ""
	}
	return installer.DryRunKeuzes{
		Host:      cfg.Host,
		Opslag:    cfg.Storage,
		Bridge:    cfg.Bridge,
		DHCP:      cfg.DHCP,
		IP:        ip,
		Gateway:   cfg.Gateway,
		Naam:      cfg.Name,
		Domein:    cfg.Domain,
		Beheerder: cfg.AdminUser,
	}
}

// dryRunReportFor bouwt het rapport: preflight via toPreflightItems (met redact), stappen uit steps in
// dezelfde volgorde; Parameters en Omschrijving gaan door redact. Beide lijsten zijn nooit nil
// en Parameters is nooit nil.
func dryRunReportFor(checks []hosts.PreflightCheck, steps []installer.DryRunStap, redact func(string) string) dryRunReport {
	stappen := make([]dryRunStapItem, 0, len(steps))
	for _, s := range steps {
		params := make(map[string]string, len(s.Parameters))
		for k, v := range s.Parameters {
			params[k] = redact(v)
		}
		stappen = append(stappen, dryRunStapItem{
			Nummer:       s.Nummer,
			Naam:         s.Naam,
			Omschrijving: redact(s.Omschrijving),
			Parameters:   params,
		})
	}
	return dryRunReport{
		Preflight: toPreflightItems(checks, redact),
		Stappen:   stappen,
	}
}

// formatDryRun maakt de tekstuitvoer. Eerst de kop msg["dryRunPreflight"] en de tabel van formatPreflightChecks
// (zet de items om naar hosts.PreflightCheck), dan een lege regel, de kop msg["dryRunSteps"] en per stap
// "<nummer>. <naam>\n   <omschrijving>\n   <k=v, k=v gesorteerd op sleutel>\n"; bij geen parameters
// msg["dryRunNoParams"]. Elke regel eindigt op "\n".
func formatDryRun(rep dryRunReport, msg messages) string {
	checks := make([]hosts.PreflightCheck, 0, len(rep.Preflight))
	for _, p := range rep.Preflight {
		checks = append(checks, hosts.PreflightCheck{Name: p.Naam, Outcome: p.Uitkomst, Message: p.Toelichting})
	}

	var b strings.Builder
	b.WriteString(msg["dryRunPreflight"])
	b.WriteString("\n")
	b.WriteString(formatPreflightChecks(checks, msg))
	b.WriteString("\n")
	b.WriteString(msg["dryRunSteps"])
	b.WriteString("\n")

	for _, s := range rep.Stappen {
		b.WriteString(fmt.Sprintf("%d. %s\n", s.Nummer, s.Naam))
		b.WriteString("   " + s.Omschrijving + "\n")
		if len(s.Parameters) == 0 {
			b.WriteString("   " + msg["dryRunNoParams"] + "\n")
			continue
		}
		keys := make([]string, 0, len(s.Parameters))
		for k := range s.Parameters {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+"="+s.Parameters[k])
		}
		b.WriteString("   " + strings.Join(parts, ", ") + "\n")
	}
	return b.String()
}
