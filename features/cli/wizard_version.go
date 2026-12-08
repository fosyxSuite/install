package cli

import (
	"context"
	"os"

	"fosyxinstaller/features/adapters"
)

// wizardVersions geeft de beschikbare Core-versies (tags, nieuwste eerst) voor de wizard,
// uit de releasebron (FOSYX_CORE_API_BASE, anders CoreAPIBase). Op de nep-adapter zonder
// gezette API-basis: nil (geen vraag). Bij een fout: nil (de wizard gaat dan door met de
// nieuwste). Netwerkfouten worden niet getoond.
func wizardVersions(ctx context.Context, opts adapters.GlobalOptions) []string {
	api := osCoreAPIBase()
	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return nil
	}
	if kind == adapters.AdapterFake && api == "" {
		return nil
	}
	rels, err := adapters.NewGitHubReleases(api).List(ctx)
	if err != nil || len(rels) == 0 {
		return nil
	}
	tags := make([]string, 0, len(rels))
	for _, r := range rels {
		tags = append(tags, r.Tag)
	}
	return tags
}
