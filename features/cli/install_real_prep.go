package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/bundle"
)

// realArtifacts zijn de pakketten voor de echte installatie: Core en het YugabyteDB-archief.
// DBM is leeg als de database online wordt gedownload (in de container).
type realArtifacts struct {
	Core adapters.CoreArtifact
	DBM  []byte
}

// coreVersionOf geeft de gekozen Core-versie uit de configuratie ("" = nieuwste).
func coreVersionOf(cfg installConfig) string {
	if cfg.Core == nil {
		return ""
	}
	return strings.TrimSpace(cfg.Core.Version)
}

// coreFor maakt de configuratie voor een versie; leeg geeft nil.
func coreFor(version string) *configCore {
	if strings.TrimSpace(version) == "" {
		return nil
	}
	return &configCore{Version: strings.TrimSpace(version)}
}

// withCoreVersion laat de vlag --core-version (als gevuld) winnen van core.version uit het bestand.
func withCoreVersion(cfg installConfig, flagValue string) installConfig {
	if strings.TrimSpace(flagValue) != "" {
		cfg.Core = coreFor(flagValue)
	}
	return cfg
}

// prepareReal is de controle vooraf van de echte installatie: hostcontrole en pakketten
// (GitHub of bundel). Alleen lezen; bij een fout is er niets op de host veranderd.
func (r *installRun) prepareReal(ctx context.Context, pm adapters.ProxmoxClient) error {
	if err := preflightHost(ctx, pm, r.cfg.Host); err != nil {
		return err
	}
	src := adapters.NewGitHubReleases(osCoreAPIBase())
	art, err := resolveArtifacts(ctx, src, coreVersionOf(r.cfg), r.bundle)
	if err != nil {
		return err
	}
	r.art = art
	return nil
}

// resolveArtifacts haalt de pakketten op.
//   - bundlePath != "": ALLES uit de bundel (os.ReadFile + bundle.ReadArtifacts, soorten
//     bundle.KindCore en bundle.KindDBM); Core: CoreArtifact{Version: "bundel", Tarball,
//     SHA256 = hex sha256 van de bytes}; src wordt NIET aangeroepen (geen netwerk).
//     Onleesbaar of beschadigd: fout die de bundel noemt (exitcode 1 in de aanroeper).
//   - anders: adapters.FetchCore(ctx, src, version); onbekende versie geeft de fout van
//     adapters.PickRelease (noemt de beschikbare versies) zonder iets te downloaden
//     (controleer eerst met src.List + PickRelease, download daarna pas via FetchCore).
//     DBM blijft nil.
func resolveArtifacts(ctx context.Context, src adapters.ReleaseSource, version, bundlePath string) (realArtifacts, error) {
	if bundlePath != "" {
		data, err := os.ReadFile(bundlePath)
		if err != nil {
			return realArtifacts{}, fmt.Errorf("bundel %s is niet leesbaar: %v", bundlePath, err)
		}
		arts, err := bundle.ReadArtifacts(data)
		if err != nil {
			return realArtifacts{}, fmt.Errorf("bundel %s is beschadigd: %v", bundlePath, err)
		}
		core, ok := arts[bundle.KindCore]
		if !ok {
			return realArtifacts{}, fmt.Errorf("bundel %s bevat geen core-pakket", bundlePath)
		}
		dbm, ok := arts[bundle.KindDBM]
		if !ok {
			return realArtifacts{}, fmt.Errorf("bundel %s bevat geen dbm-pakket", bundlePath)
		}
		sum := sha256.Sum256(core)
		return realArtifacts{
			Core: adapters.CoreArtifact{
				Version: "bundel",
				Tarball: core,
				SHA256:  hex.EncodeToString(sum[:]),
			},
			DBM: dbm,
		}, nil
	}

	rels, err := src.List(ctx)
	if err != nil {
		return realArtifacts{}, fmt.Errorf("geen release beschikbaar of bereikbaar: %v; een offline-bundel kan met --offline --bundle", err)
	}
	if _, err := adapters.PickRelease(rels, version); err != nil {
		return realArtifacts{}, err
	}
	core, err := adapters.FetchCore(ctx, src, version)
	if err != nil {
		return realArtifacts{}, err
	}
	return realArtifacts{Core: core}, nil
}

// preflightHost controleert alleen lezend of de echte host de installatie aankan:
// adapters.RunHostCheck(ctx, pm, host, "real"); is hc.OK onwaar, geef een fout met hc.Problems
// (kommagescheiden, aanhef "host niet geschikt:"). Implementeert pm ook
// interface{ CheckSSH(context.Context) error }, roep dat dan aan (SSH niet bereikbaar =
// fout). Geen enkele schrijfaanroep (create/start/stop/delete/exec) op pm.
func preflightHost(ctx context.Context, pm adapters.ProxmoxClient, host string) error {
	hc, err := adapters.RunHostCheck(ctx, pm, host, "real")
	if err != nil {
		return err
	}
	if !hc.OK {
		return fmt.Errorf("host niet geschikt: %s", strings.Join(hc.Problems, ", "))
	}
	if checker, ok := pm.(interface {
		CheckSSH(context.Context) error
	}); ok {
		if err := checker.CheckSSH(ctx); err != nil {
			return err
		}
	}
	return nil
}
