package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/platform"
)

type output struct {
	stdout io.Writer
	stderr io.Writer
	msg    messages
	redact *platform.Redactor
	// adminNote is alleen gezet bij `app install`; withCore vult hem (zie install_core_logic.go).
	adminNote *adminPasswordNote
}

func (out output) text(text string) int {
	if _, err := io.WriteString(out.stdout, text); err != nil {
		return out.failure(exitFailure, out.msg["writeFailure"])
	}
	return exitOK
}

func (out output) json(value any) int {
	if err := json.NewEncoder(out.stdout).Encode(value); err != nil {
		return out.failure(exitFailure, out.msg["writeFailure"])
	}
	return exitOK
}

func (out output) failure(code int, message string) int {
	fmt.Fprintln(out.stderr, out.redact.Redact(message))
	return code
}

func (out output) usageError(format string, args ...any) int {
	return out.failure(exitUsage, fmt.Sprintf(format, args...)+"\n"+out.msg["helpHint"])
}

func (out output) adapterError(err error) int {
	return out.failure(adapters.ExitCode(err), adapters.FriendlyError(err))
}

func (out output) hostReport(report adapters.HostCheck, asJSON bool) int {
	if asJSON {
		return out.json(redactHostReport(report, out.redact.Redact))
	}
	return out.text(out.redact.Redact(adapters.FormatHostCheck(report)))
}

// Maskeer de gegevens vóór JSON-serialisatie zodat sleutels en JSON-syntax intact blijven.
func redactHostReport(report adapters.HostCheck, redact func(string) string) adapters.HostCheck {
	report.Host = redact(report.Host)
	report.Adapter = redact(report.Adapter)
	report.Version = redact(report.Version)
	report.MissingPrivileges = redactStrings(report.MissingPrivileges, redact)
	report.Problems = redactStrings(report.Problems, redact)

	report.Storages = slices.Clone(report.Storages)
	for i, storage := range report.Storages {
		storage.Name = redact(storage.Name)
		storage.Type = redact(storage.Type)
		storage.Content = redactStrings(storage.Content, redact)
		report.Storages[i] = storage
	}

	report.Bridges = slices.Clone(report.Bridges)
	for i, bridge := range report.Bridges {
		bridge.Name = redact(bridge.Name)
		bridge.Address = redact(bridge.Address)
		report.Bridges[i] = bridge
	}
	return report
}

func redactStrings(values []string, redact func(string) string) []string {
	result := slices.Clone(values)
	for i, value := range result {
		result[i] = redact(value)
	}
	return result
}
