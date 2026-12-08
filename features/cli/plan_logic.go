package cli

import (
	"errors"
	"flag"
	"io"
)

// planArgs zijn de ingelezen opties van `app plan`.
type planArgs struct {
	Values map[string]string // alleen expliciet opgegeven vlaggen, sleutels als plan.InvoerSleutels
	Config string            // pad van --config, leeg als niet gegeven
}

// parsePlanArgs leest de opties van `app plan` met flag.NewFlagSet (ContinueOnError, uitvoer weggooien):
// --host, --storage, --bridge, --ip, --gateway, --name, --domain (string), --dhcp (bool, ook --dhcp=false)
// en --config (string). Alleen vlaggen die de gebruiker echt gaf komen in Values (gebruik fs.Visit);
// dhcp wordt "true" of "false". Positionele argumenten of een onbekende vlag => fout (de aanroeper toont
// msg["planArgs"] en exitcode 2).
func parsePlanArgs(args []string) (planArgs, error) {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for _, name := range []string{"host", "storage", "bridge", "ip", "gateway", "name", "domain", "config"} {
		fs.String(name, "", "")
	}
	fs.Bool("dhcp", false, "")
	if err := fs.Parse(args); err != nil {
		return planArgs{}, err
	}
	if fs.NArg() > 0 {
		return planArgs{}, errors.New("onverwacht positioneel argument: " + fs.Arg(0))
	}
	result := planArgs{Values: map[string]string{}}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "config" {
			result.Config = f.Value.String()
			return
		}
		result.Values[f.Name] = f.Value.String()
	})
	return result, nil
}
