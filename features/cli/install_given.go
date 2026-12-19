package cli

import (
	"context"
	"fmt"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
)

// checkGiven controleert op de nepadapter vóór het aanmaken dat de opgegeven opslag en
// bridge op de nephost bestaan (installer.CheckGiven). Bij een fout is er niets
// aangemaakt. Zonder automatische flow (config met storage, bridge en name) zet hij bij
// DHCP ook r.choice, zodat --json template, storage, bridge en ip_mode toont. Andere
// adapters en hosts zonder hostfeiten: niets doen.
func (r *installRun) checkGiven(ctx context.Context, pm adapters.ProxmoxClient) error {
	if r.kind != adapters.AdapterFake {
		return nil
	}
	api, ok := pm.(adapters.HostFactsAPI)
	if !ok {
		return nil
	}
	facts, err := api.HostFacts(ctx)
	if err != nil {
		return fmt.Errorf("hostgegevens ophalen is mislukt: %w", err)
	}
	if err := installer.CheckGiven(facts, r.cfg.Storage, r.cfg.Bridge); err != nil {
		return fmt.Errorf("%w\nEr is niets aangemaakt.", err)
	}
	if !r.auto && r.cfg.DHCP {
		r.choice = &installer.AutoChoice{
			Node: facts.Node, Storage: r.cfg.Storage, Bridge: r.cfg.Bridge, VMID: r.spec.VMID,
			Name: r.cfg.Name, Template: installer.TemplateFile,
			IPv4: "dhcp", IPv6: false, IPMode: installer.AutoIPMode,
		}
	}
	return nil
}
