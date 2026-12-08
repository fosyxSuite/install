package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// decodeInstallConfig controleert de exacte JSON-sleutels vóór de getypeerde decodering en meldt uitsluitend bekende veldnamen.
func decodeInstallConfig(data []byte) (installConfig, *configIssue) {
	fields, issue := readConfigObject(data)
	if issue != nil {
		return installConfig{}, issue
	}
	if issue := checkConfigFields(fields, "", "host", "storage", "bridge", "ip", "dhcp", "name", "domain", "admin", "core"); issue != nil {
		return installConfig{}, issue
	}

	if raw, present := fields["admin"]; present {
		if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
			return installConfig{}, &configIssue{key: "configValue", field: "admin"}
		}
		admin, issue := readConfigObject(raw)
		if issue != nil {
			return installConfig{}, issue
		}
		if issue := checkConfigFields(admin, "admin.", "username", "password_ref"); issue != nil {
			return installConfig{}, issue
		}
	}
	if raw, present := fields["core"]; present {
		if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
			return installConfig{}, &configIssue{key: "configValue", field: "core"}
		}
		core, issue := readConfigObject(raw)
		if issue != nil {
			return installConfig{}, issue
		}
		if issue := checkConfigFields(core, "core.", "version"); issue != nil {
			return installConfig{}, issue
		}
	}

	var cfg installConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		if mismatch, ok := err.(*json.UnmarshalTypeError); ok {
			return installConfig{}, &configIssue{key: "configValue", field: mismatch.Field}
		}
		return installConfig{}, &configIssue{key: "configJSON"}
	}
	return cfg, nil
}

// readConfigObject leest één volledig JSON-object en ontdekt dubbele sleutels en wachtwoordvelden voordat waarden worden opgeslagen.
func readConfigObject(data []byte) (map[string]json.RawMessage, *configIssue) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil, &configIssue{key: "configJSON"}
	}

	fields := make(map[string]json.RawMessage)
	var issue *configIssue
	for decoder.More() {
		token, err := decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, &configIssue{key: "configJSON"}
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, &configIssue{key: "configJSON"}
		}
		if issue != nil {
			continue
		}
		if strings.EqualFold(key, "password") || strings.EqualFold(key, "admin_password") {
			issue = &configIssue{key: "configPassword"}
		} else if _, duplicate := fields[key]; duplicate {
			issue = &configIssue{key: "configField"}
		} else {
			fields[key] = value
		}
	}
	end, err := decoder.Token()
	if err != nil || end != json.Delim('}') {
		return nil, &configIssue{key: "configJSON"}
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, &configIssue{key: "configJSON"}
	}
	if issue != nil {
		return nil, issue
	}
	return fields, nil
}

// checkConfigFields weigert onbekende sleutels en meldt daarna null-waarden in de volgorde van het schema.
func checkConfigFields(fields map[string]json.RawMessage, prefix string, allowed ...string) *configIssue {
	for key := range fields {
		if !slices.Contains(allowed, key) {
			return &configIssue{key: "configField"}
		}
	}
	for _, key := range allowed {
		if bytes.Equal(bytes.TrimSpace(fields[key]), []byte("null")) {
			return &configIssue{key: "configValue", field: prefix + key}
		}
	}
	return nil
}

// mergeInstallConfig bewaart expliciete lege en false-waarden en vervangt de netwerkmodus alleen bij één expliciete modus.
func mergeInstallConfig(file, flags installConfig, explicit map[string]bool) installConfig {
	for _, override := range []struct {
		name  string
		dst   *string
		value string
	}{
		{"host", &file.Host, flags.Host},
		{"storage", &file.Storage, flags.Storage},
		{"bridge", &file.Bridge, flags.Bridge},
		{"ip", &file.IP, flags.IP},
		{"name", &file.Name, flags.Name},
		{"domain", &file.Domain, flags.Domain},
		{"admin", &file.Admin.Username, flags.Admin.Username},
		{"admin-password-ref", &file.Admin.PasswordRef, flags.Admin.PasswordRef},
	} {
		if explicit[override.name] {
			*override.dst = override.value
		}
	}

	switch {
	case explicit["dhcp"]:
		file.DHCP = flags.DHCP
		if file.DHCP && !explicit["ip"] {
			file.IP = ""
		}
	case explicit["ip"] && strings.TrimSpace(file.IP) != "":
		file.DHCP = false
	}
	return file
}

// domainOrIP geeft het domein, of bij een leeg domein het IP-adres (de inlog-URL gebruikt dan het IP).
func domainOrIP(cfg installConfig) string {
	if strings.TrimSpace(cfg.Domain) != "" {
		return cfg.Domain
	}
	return cfg.IP
}

// validateInstallConfig meldt het eerste ontbrekende verplichte veld en controleert daarna netwerk en wachtwoordverwijzing.
// Een domein is niet verplicht als er een IP-adres is.
func validateInstallConfig(cfg installConfig) *configIssue {
	for _, field := range []struct{ name, value string }{
		{"host", cfg.Host},
		{"storage", cfg.Storage},
		{"bridge", cfg.Bridge},
		{"name", cfg.Name},
		{"domain", domainOrIP(cfg)},
		{"admin.username", cfg.Admin.Username},
		{"admin.password_ref", cfg.Admin.PasswordRef},
	} {
		if strings.TrimSpace(field.value) == "" {
			return &configIssue{key: "configMissing", field: field.name}
		}
	}
	if issue := validateConfigNetwork(cfg.IP, cfg.DHCP); issue != nil {
		return issue
	}
	return validatePasswordRef(cfg.Admin.PasswordRef)
}

// validateConfigNetwork vereist DHCP met een leeg IP-veld of een geldig statisch IPv4- of IPv6-adres met optionele CIDR-prefix.
func validateConfigNetwork(ip string, dhcp bool) *configIssue {
	empty := strings.TrimSpace(ip) == ""
	if dhcp {
		if !empty {
			return &configIssue{key: "configNetwork"}
		}
		return nil
	}
	if empty {
		return &configIssue{key: "configMissing", field: "ip"}
	}

	var err error
	if strings.Contains(ip, "/") {
		_, err = netip.ParsePrefix(ip)
	} else {
		_, err = netip.ParseAddr(ip)
	}
	if err != nil {
		return &configIssue{key: "configValue", field: "ip"}
	}
	return nil
}

// validatePasswordRef valideert het schema en de bestemming van de verwijzing zonder die uit te lezen.
func validatePasswordRef(ref string) *configIssue {
	kind, target, _ := strings.Cut(ref, ":")
	invalid := &configIssue{key: "configRef"}
	if strings.TrimSpace(target) == "" {
		return invalid
	}

	switch kind {
	case "secret", "file":
		return nil
	case "env":
		for i, char := range target {
			letter := ('a' <= char && char <= 'z') || ('A' <= char && char <= 'Z')
			digit := '0' <= char && char <= '9'
			if !letter && char != '_' && !(i > 0 && digit) {
				return invalid
			}
		}
		return nil
	default:
		return invalid
	}
}

// formatInstallConfig toont gemaskeerde waarden in vaste volgorde en houdt elke waarde op één terminalregel.
func formatInstallConfig(cfg installConfig, msg messages) string {
	var out strings.Builder
	fmt.Fprintln(&out, msg["configHeading"])
	for _, row := range []struct{ name, value string }{
		{"host", strconv.Quote(cfg.Host)},
		{"storage", strconv.Quote(cfg.Storage)},
		{"bridge", strconv.Quote(cfg.Bridge)},
		{"ip", strconv.Quote(cfg.IP)},
		{"dhcp", strconv.FormatBool(cfg.DHCP)},
		{"name", strconv.Quote(cfg.Name)},
		{"domain", strconv.Quote(cfg.Domain)},
		{"admin.username", strconv.Quote(cfg.Admin.Username)},
		{"admin.password_ref", strconv.Quote(cfg.Admin.PasswordRef)},
	} {
		if row.name == "ip" && strings.TrimSpace(cfg.IP) == "" {
			continue
		}
		fmt.Fprintf(&out, "%-*s  %s\n", len("admin.password_ref"), row.name, row.value)
	}
	return out.String()
}
