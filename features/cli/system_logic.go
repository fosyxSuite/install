package cli

import (
	"errors"
	"fmt"
	"fosyxinstaller/features/adapters"
	"strings"
	"unicode/utf8"
)

// EnvFakeDNSFail: "1" laat op de nepadapter alleen de DNS-meting mislukken.
const EnvFakeDNSFail = "APP_FAKE_DNS_FAIL"

// systemArgs zijn de argumenten van `app system NAAM [--json]`.
type systemArgs struct {
	Host string
	JSON bool
}

// systemReport is de JSON-uitvoer van `app system --json`. Elke meting heeft een eigen
// foutveld; een gelukte meting heeft een lege fout ("").
type systemReport struct {
	CPUCores         int    `json:"cpu_cores"`
	CPUError         string `json:"cpu_error"`
	MemoryMB         int    `json:"memory_mb"`
	MemoryError      string `json:"memory_error"`
	DiskFreeGB       int    `json:"disk_free_gb"`
	DiskError        string `json:"disk_error"`
	NetworkOK        bool   `json:"network_ok"`
	NetworkError     string `json:"network_error"`
	ClockSkewSeconds int    `json:"clock_skew_seconds"`
	ClockError       string `json:"clock_error"`
	DNSOK            bool   `json:"dns_ok"`
	DNSName          string `json:"dns_name"`
	DNSError         string `json:"dns_error"`
	InternetOK       bool   `json:"internet_ok"`
	InternetError    string `json:"internet_error"`
}

// parseSystemArgs haalt de hostnaam en --json uit args. --json mag voor of na de naam staan.
// Fouten (errors.New met leesbare Nederlandse tekst, zonder het hele argument als het met '-' begint
// te herhalen anders dan "onbekende vlag: X"): geen hostnaam, lege naam, onbekende vlag
// (alles met '-' behalve --json), of meer dan één hostnaam ("onverwacht extra argument: X").
func parseSystemArgs(args []string) (systemArgs, error) {
	var a systemArgs
	for _, arg := range args {
		switch {
		case arg == "--json":
			a.JSON = true
		case arg == "":
			return systemArgs{}, errors.New("lege hostnaam")
		case strings.HasPrefix(arg, "-"):
			return systemArgs{}, errors.New("onbekende vlag: " + arg)
		case a.Host != "":
			return systemArgs{}, errors.New("onverwacht extra argument: " + arg)
		default:
			a.Host = arg
		}
	}
	if a.Host == "" {
		return systemArgs{}, errors.New("geen hostnaam opgegeven")
	}
	return a, nil
}

// applyFakeDNSFail geeft een kopie van sc waarin alleen de DNS-meting mislukt als getenv(EnvFakeDNSFail)
// "1" is: DNSOK=false en DNSErr=errors.New("DNS-opzoeking van <DNSName> mislukt"). Begin bij
// DefaultFakeSystemInfo() als sc.System nil is, anders bij een kopie van *sc.System (nooit in place wijzigen).
// Andere waarde of leeg: sc ongewijzigd. Alle andere metingen en fouten blijven zoals ze zijn.
func applyFakeDNSFail(sc adapters.Scenario, getenv func(string) string) adapters.Scenario {
	if getenv(EnvFakeDNSFail) != "1" {
		return sc
	}
	var info adapters.SystemInfo
	if sc.System == nil {
		info = adapters.DefaultFakeSystemInfo()
	} else {
		info = *sc.System
	}
	info.DNSOK = false
	info.DNSErr = errors.New("DNS-opzoeking van " + info.DNSName + " mislukt")
	sc.System = &info
	return sc
}

// systemReportFor zet SystemInfo om naar systemReport: waarden 1-op-1, per Err-veld de tekst
// redact(err.Error()) of "" bij nil. DNSName gaat ook door redact.
func systemReportFor(info adapters.SystemInfo, redact func(string) string) systemReport {
	errText := func(err error) string {
		if err == nil {
			return ""
		}
		return redact(err.Error())
	}
	return systemReport{
		CPUCores:         info.CPUCores,
		CPUError:         errText(info.CPUErr),
		MemoryMB:         info.MemoryMB,
		MemoryError:      errText(info.MemoryErr),
		DiskFreeGB:       info.DiskFreeGB,
		DiskError:        errText(info.DiskErr),
		NetworkOK:        info.NetworkOK,
		NetworkError:     errText(info.NetworkErr),
		ClockSkewSeconds: info.ClockSkewSeconds,
		ClockError:       errText(info.ClockErr),
		DNSOK:            info.DNSOK,
		DNSName:          redact(info.DNSName),
		DNSError:         errText(info.DNSErr),
		InternetOK:       info.InternetOK,
		InternetError:    errText(info.InternetErr),
	}
}

// formatSystemReport maakt de tabel voor mensen: kopregel msg["systemColName"] en msg["systemColValue"],
// daarna zeven regels in de volgorde cpu, geheugen, schijf, netwerk, klok, dns, internet (namen uit
// msg["systemName.cpu"], ..."systemName.internet"). Uitlijning als formatPreflightChecks (breedte in runes,
// twee spaties, laatste kolom zonder opvulling, elke regel eindigt op "\n").
// Waarde per meting: heeft de fout-tekst een waarde dan fmt.Sprintf(msg["systemError"], fout), anders:
//
//	cpu: fmt.Sprintf(msg["systemCores"], n)  ("4 kernen"); geheugen: "<n> MB"; schijf: "<n> GB";
//	netwerk/internet: msg["systemOK"] als true, anders msg["systemNotOK"];
//	klok: fmt.Sprintf(msg["systemSeconds"], n) ("0 seconden", "90 seconden", "-30 seconden");
//	dns: bij ok "ok (<DNSName>)" (msg["systemOK"] + " (" + naam + ")"), anders msg["systemNotOK"].
func formatSystemReport(rep systemReport, msg messages) string {
	okText := func(b bool) string {
		if b {
			return msg["systemOK"]
		}
		return msg["systemNotOK"]
	}
	valueOrErr := func(errText, value string) string {
		if errText != "" {
			return fmt.Sprintf(msg["systemError"], errText)
		}
		return value
	}

	rows := [][2]string{
		{msg["systemColName"], msg["systemColValue"]},
		{msg["systemName.cpu"], valueOrErr(rep.CPUError, fmt.Sprintf(msg["systemCores"], rep.CPUCores))},
		{msg["systemName.memory"], valueOrErr(rep.MemoryError, fmt.Sprintf("%d MB", rep.MemoryMB))},
		{msg["systemName.disk"], valueOrErr(rep.DiskError, fmt.Sprintf("%d GB", rep.DiskFreeGB))},
		{msg["systemName.network"], valueOrErr(rep.NetworkError, okText(rep.NetworkOK))},
		{msg["systemName.clock"], valueOrErr(rep.ClockError, fmt.Sprintf(msg["systemSeconds"], rep.ClockSkewSeconds))},
		{msg["systemName.dns"], valueOrErr(rep.DNSError, dnsValue(rep, msg))},
		{msg["systemName.internet"], valueOrErr(rep.InternetError, okText(rep.InternetOK))},
	}

	width := 0
	for _, r := range rows {
		if n := utf8.RuneCountInString(r[0]); n > width {
			width = n
		}
	}

	var b strings.Builder
	for _, r := range rows {
		b.WriteString(r[0])
		b.WriteString(strings.Repeat(" ", width-utf8.RuneCountInString(r[0])+2))
		b.WriteString(r[1])
		b.WriteString("\n")
	}
	return b.String()
}

// dnsValue geeft de waarde van de dns-meting zonder fout: "ok (<naam>)" of msg["systemNotOK"].
func dnsValue(rep systemReport, msg messages) string {
	if !rep.DNSOK {
		return msg["systemNotOK"]
	}
	return msg["systemOK"] + " (" + rep.DNSName + ")"
}
