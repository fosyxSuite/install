package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/bundle"
)

// createArgs zijn de vier verplichte vlaggen van `app bundle create`.
type createArgs struct {
	Template, Core, DBM, Out string
}

// parseBundleCreateArgs leest --template, --core, --dbm en --out (met flag.FlagSet, ContinueOnError,
// uitvoer weggegooid; ook de vorm --out=pad). Geeft een fout als een vlag ontbreekt of leeg is, bij een
// onbekende vlag en bij losse argumenten (flagset.NArg() > 0). De fout is alleen voor intern gebruik.
func parseBundleCreateArgs(args []string) (createArgs, error) {
	var a createArgs
	fs := flag.NewFlagSet("bundle create", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&a.Template, "template", "", "")
	fs.StringVar(&a.Core, "core", "", "")
	fs.StringVar(&a.DBM, "dbm", "", "")
	fs.StringVar(&a.Out, "out", "", "")
	if err := fs.Parse(args); err != nil {
		return createArgs{}, err
	}
	if fs.NArg() > 0 {
		return createArgs{}, errors.New("onverwacht losse argument")
	}
	if a.Template == "" || a.Core == "" || a.DBM == "" || a.Out == "" {
		return createArgs{}, errors.New("vlag ontbreekt of is leeg")
	}
	return a, nil
}

// readPackFiles leest de drie bestanden van a (in de volgorde template, core, dbm) en geeft PackFiles met
// Soort bundle.KindTemplate/KindCore/KindDBM en Pad "template/<bestandsnaam>", "core/<bestandsnaam>",
// "dbm/<bestandsnaam>" (filepath.Base van het opgegeven pad). Lukt het lezen van een bestand niet, geef dan
// (nil, <het pad zoals opgegeven>, err) en lees niet verder.
func readPackFiles(a createArgs) (files []bundle.PackFile, badPath string, err error) {
	bronnen := []struct {
		soort string
		map_  string
		pad   string
	}{
		{bundle.KindTemplate, "template", a.Template},
		{bundle.KindCore, "core", a.Core},
		{bundle.KindDBM, "dbm", a.DBM},
	}
	files = make([]bundle.PackFile, 0, len(bronnen))
	for _, b := range bronnen {
		data, err := os.ReadFile(b.pad)
		if err != nil {
			return nil, b.pad, err
		}
		files = append(files, bundle.PackFile{
			Soort: b.soort,
			Pad:   b.map_ + "/" + filepath.Base(b.pad),
			Data:  data,
		})
	}
	return files, "", nil
}

// runBundleCreate voert `app bundle create ...` uit: 0 bij succes, 2 bij ontbrekende vlag, 1 bij een
// onleesbaar bestand of schrijffout. Er wordt pas geschreven als alle bestanden gelezen zijn.
func runBundleCreate(args []string, opts adapters.GlobalOptions, out output) int {
	a, err := parseBundleCreateArgs(args)
	if err != nil {
		return out.failure(exitUsage, out.msg["bundleCreateUsage"])
	}
	files, bad, err := readPackFiles(a)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["bundleReadFile"], bad))
	}
	data, err := bundle.MakeBundle(files)
	if err != nil {
		return out.failure(exitFailure, err.Error())
	}
	if err := os.WriteFile(a.Out, data, 0o644); err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["bundleWriteFail"], a.Out))
	}
	if opts.JSON {
		return out.json(map[string]any{"bundel": a.Out, "bestanden": len(files)})
	}
	return out.text(fmt.Sprintf(out.msg["bundleCreated"]+"\n", a.Out, len(files)))
}
