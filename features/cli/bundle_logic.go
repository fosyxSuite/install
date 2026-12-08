package cli

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"fosyxinstaller/features/bundle"
)

// offlineArgs zijn de offline-vlaggen van `app install`.
type offlineArgs struct {
	Offline bool
	Bundle  string
}

// parseOfflineArgs haalt --offline, --offline=true|false, --bundle PAD en --bundle=PAD uit args en
// geeft de overige argumenten ongewijzigd en in volgorde terug. Fout (Nederlandse tekst):
// --bundle zonder waarde (leeg of begint met "-"), of Offline zonder Bundle ("--offline vraagt --bundle PAD").
// Een --bundle zonder --offline is toegestaan (Offline=false, Bundle gevuld), geen fout.
func parseOfflineArgs(args []string) (offlineArgs, []string, error) {
	bundleOK := func(v string) bool {
		return v != "" && !strings.HasPrefix(v, "-")
	}
	var out offlineArgs
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--offline":
			out.Offline = true
		case strings.HasPrefix(a, "--offline="):
			switch strings.TrimPrefix(a, "--offline=") {
			case "true":
				out.Offline = true
			case "false":
				out.Offline = false
			default:
				return offlineArgs{}, nil, errors.New("--offline accepteert alleen true of false")
			}
		case a == "--bundle":
			if i+1 >= len(args) || !bundleOK(args[i+1]) {
				return offlineArgs{}, nil, errors.New("--bundle vraagt een pad")
			}
			i++
			out.Bundle = args[i]
		case strings.HasPrefix(a, "--bundle="):
			v := strings.TrimPrefix(a, "--bundle=")
			if !bundleOK(v) {
				return offlineArgs{}, nil, errors.New("--bundle vraagt een pad")
			}
			out.Bundle = v
		default:
			rest = append(rest, a)
		}
	}
	if out.Offline && out.Bundle == "" {
		return offlineArgs{}, nil, errors.New("--offline vraagt --bundle PAD")
	}
	return out, rest, nil
}

// formatBundleReport maakt de tekst van `app bundle verify`: eerst een kopregel
// (msg["bundleOK"] met %d = aantal items bij rep.OK, anders msg["bundleBad"]), daarna per item een regel
// "  <ok|FOUT>  <soort>  <pad>" met msg["bundleItemOK"] of msg["bundleItemBad"], en bij een fout
// ": <reden>" erachter. Soort en pad zijn uitgelijnd in kolommen (breedte in runes). Heeft rep.Fout,
// dan komt na de kopregel een regel "  <rep.Fout>". Eindigt op een nieuwe regel.
func formatBundleReport(rep bundle.Report, msg messages) string {
	var b strings.Builder
	if rep.OK {
		b.WriteString(fmt.Sprintf(msg["bundleOK"], len(rep.Items)))
	} else {
		b.WriteString(msg["bundleBad"])
	}
	b.WriteString("\n")
	if rep.Fout != "" {
		b.WriteString("  " + rep.Fout + "\n")
	}

	wSoort, wPad := 0, 0
	for _, it := range rep.Items {
		if n := utf8.RuneCountInString(it.Soort); n > wSoort {
			wSoort = n
		}
		if n := utf8.RuneCountInString(it.Pad); n > wPad {
			wPad = n
		}
	}

	for _, it := range rep.Items {
		status := msg["bundleItemOK"]
		if !it.OK {
			status = msg["bundleItemBad"]
		}
		line := "  " + status + "  " + bundleReportPad(it.Soort, wSoort) + "  "
		if it.OK || it.Reden == "" {
			line += it.Pad
		} else {
			line += bundleReportPad(it.Pad, wPad) + ": " + it.Reden
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// bundleReportPad vult s aan met spaties tot width runes.
func bundleReportPad(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

// formatOfflineDryRun maakt de tekst van `app install --offline --bundle PAD --dry-run` zonder config:
// regel 1 msg["offlineNoInternet"], dan msg["offlineBundle"] met %s = pad, en per item
// "  <soort>  <pad>". Geen geheimen, geen tijd. Eindigt op een nieuwe regel.
func formatOfflineDryRun(rep bundle.Report, path string, msg messages) string {
	var b strings.Builder
	b.WriteString(msg["offlineNoInternet"])
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf(msg["offlineBundle"], path))
	b.WriteString("\n")
	for _, it := range rep.Items {
		b.WriteString("  " + it.Soort + "  " + it.Pad + "\n")
	}
	return b.String()
}

// hasConfigFlag is waar als args --config of -config bevat (ook met =waarde).
func hasConfigFlag(args []string) bool {
	for _, a := range args {
		if strings.TrimLeft(a, "-") == "config" || strings.HasPrefix(strings.TrimLeft(a, "-"), "config=") {
			return strings.HasPrefix(a, "-")
		}
	}
	return false
}
