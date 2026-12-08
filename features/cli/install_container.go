package cli

import (
	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
	"strings"
)

// withContainer vervangt de VMID-stappen create-container en start-container door de
// stappen op naam (installer.WithContainerSteps). Alleen voor de nep-adapter: bij een
// andere adapter, of als pm geen installer.ContainerStopAPI is, blijven de stappen
// ongewijzigd.
func (r *installRun) withContainer(steps []installer.Step, pm adapters.ProxmoxClient) []installer.Step {
	if r.kind != adapters.AdapterFake {
		return steps
	}
	api, ok := pm.(installer.ContainerStopAPI)
	if !ok {
		return steps
	}
	return installer.WithContainerSteps(steps, api, containerSpecFor(r.cfg, r.spec))
}

// containerSpecFor zet de installatiekeuzes om naar de containerspecificatie op naam:
// Name = spec.Hostname, Storage en Bridge uit cfg, DHCP = cfg.DHCP, IP = getrimde
// cfg.IP als DHCP uit staat (anders leeg), Gateway leeg, MemoryMB, Cores, DiskGB en
// Template uit spec (de uitkomst van buildLXCSpec). Pure functie.
func containerSpecFor(cfg installConfig, spec adapters.LXCSpec) adapters.ContainerSpec {
	ip := ""
	if !cfg.DHCP {
		ip = strings.TrimSpace(cfg.IP)
	}
	return adapters.ContainerSpec{
		Name:     spec.Hostname,
		Storage:  cfg.Storage,
		Bridge:   cfg.Bridge,
		DHCP:     cfg.DHCP,
		IP:       ip,
		Gateway:  "",
		MemoryMB: spec.MemoryMB,
		Cores:    spec.Cores,
		DiskGB:   spec.DiskGB,
		Template: spec.Template,
	}
}
