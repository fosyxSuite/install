package pvelocal

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var stepText = map[string]string{
	StepHosts:      "Hostnaam en /etc/hosts controleren",
	StepRepository: "Proxmox-pakketbron toevoegen",
	StepUpgrade:    "Systeem bijwerken",
	StepKernel:     "Proxmox-kernel installeren",
	StepReboot:     "Herstarten",
	StepPackages:   "Proxmox VE installeren",
	StepNetworking: "Netwerkdienst controleren",
	StepCleanup:    "Debian-kernel en os-prober opruimen",
	StepBridge:     "Netwerkbrug vmbr0 inrichten",
}

// Run voert de installatie uit of hervat hem (zie Steps() voor de volgorde). Bestaat UnitPath,
// dan ruimt de hervat-eenheid zichzelf op. Mislukte stappen blijven niet-klaar; de fout is een *StepError.
func Run(ctx context.Context, sys Sys, opt Options) (Outcome, error) {
	st := LoadState(sys)
	if fileExists(sys, UnitPath) {
		_, _ = sys.Run(ctx, Cmd{Name: "systemctl", Args: []string{"disable", UnitName}})
		_ = sys.Remove(UnitPath)
		_, _ = sys.Run(ctx, Cmd{Name: "systemctl", Args: []string{"daemon-reload"}})
	}
	steps := Steps()
	for i, step := range steps {
		if st.has(step) {
			continue
		}
		if step == StepReboot {
			return doReboot(ctx, sys, opt, st)
		}
		notify(opt, fmt.Sprintf("[%d/%d] %s", i+1, len(steps), stepText[step]))
		if err := stepFuncs[step](ctx, sys, opt); err != nil {
			return Outcome{}, asStepError(step, err)
		}
		st.Done = append(st.Done, step)
		if err := saveState(sys, st); err != nil {
			return Outcome{}, asStepError(step, err)
		}
	}
	return Outcome{Done: true}, nil
}

var stepFuncs = map[string]func(context.Context, Sys, Options) error{
	StepHosts:      stepHosts,
	StepRepository: stepRepository,
	StepUpgrade:    stepUpgrade,
	StepKernel:     stepKernel,
	StepPackages:   stepPackages,
	StepNetworking: stepNetworking,
	StepCleanup:    stepCleanup,
	StepBridge:     stepBridge,
}

func asStepError(step string, err error) error {
	var se *StepError
	if errors.As(err, &se) {
		return err
	}
	return &StepError{Step: step, Cmd: "-", Line: lastLine(err.Error())}
}

func doReboot(ctx context.Context, sys Sys, opt Options, st State) (Outcome, error) {
	notify(opt, "De server herstart nu; de installatie gaat daarna automatisch verder.")
	if err := sys.WriteFile(UnitPath, []byte(ResumeUnit(opt.Exe)), 0o644); err != nil {
		return Outcome{}, asStepError(StepReboot, err)
	}
	if _, err := runCmd(ctx, sys, StepReboot, Cmd{Name: "systemctl", Args: []string{"enable", UnitName}}); err != nil {
		return Outcome{}, err
	}
	if _, err := runCmd(ctx, sys, StepReboot, Cmd{Name: "systemctl", Args: []string{"daemon-reload"}}); err != nil {
		return Outcome{}, err
	}
	st.Done = append(st.Done, StepReboot)
	if err := saveState(sys, st); err != nil {
		return Outcome{}, asStepError(StepReboot, err)
	}
	if err := sys.Reboot(ctx); err != nil {
		return Outcome{}, asStepError(StepReboot, err)
	}
	return Outcome{Rebooting: true}, nil
}

// primaryNet haalt de primaire netwerkkaart op via `ip`.
func primaryNet(ctx context.Context, sys Sys, step string) (PrimaryNet, error) {
	route, err := runCmd(ctx, sys, step, Cmd{Name: "ip", Args: []string{"-4", "route", "get", ProbeIP}})
	if err != nil {
		return PrimaryNet{}, err
	}
	rf := strings.Fields(route)
	iface := wordAfter(rf, "dev")
	addr, err := runCmd(ctx, sys, step, Cmd{Name: "ip", Args: []string{"-4", "-o", "addr", "show", "dev", iface}})
	if err != nil {
		return PrimaryNet{}, err
	}
	n, err := ParsePrimary(route, addr)
	if err != nil {
		return PrimaryNet{}, &StepError{Step: step, Cmd: "ip -4 route get " + ProbeIP, Line: err.Error()}
	}
	return n, nil
}

// stepHosts herstelt /etc/hosts als de hostnaam alleen naar loopback wijst.
func stepHosts(ctx context.Context, sys Sys, opt Options) error {
	ipOut, err := sys.Run(ctx, Cmd{Name: "hostname", Args: []string{"--ip-address"}})
	if err != nil {
		ipOut = ""
	}
	if !HostsNeedFix(ipOut) {
		return nil
	}
	hn, err := runCmd(ctx, sys, StepHosts, Cmd{Name: "hostname"})
	if err != nil {
		return err
	}
	hn = strings.TrimSpace(hn)
	n, err := primaryNet(ctx, sys, StepHosts)
	if err != nil {
		return err
	}
	cur, _ := sys.ReadFile(HostsPath)
	if err := sys.WriteFile(HostsPath, []byte(FixHosts(string(cur), hn, n.IP)), 0o644); err != nil {
		return err
	}
	notify(opt, "/etc/hosts aangepast: "+hn+" -> "+n.IP)
	return nil
}

// stepRepository controleert de keyring op sha256 en schrijft keyring en bronnenbestand.
func stepRepository(ctx context.Context, sys Sys, opt Options) error {
	data, err := sys.Download(ctx, KeyringURL)
	if err != nil {
		return &StepError{Step: StepRepository, Cmd: "download keyring", Line: lastLine(err.Error())}
	}
	if err := VerifyKeyring(data); err != nil {
		return &StepError{Step: StepRepository, Cmd: "sha256sum " + KeyringPath, Line: err.Error()}
	}
	if err := sys.WriteFile(KeyringPath, data, 0o644); err != nil {
		return err
	}
	return sys.WriteFile(SourcesPath, []byte(SourcesFile()), 0o644)
}

func stepUpgrade(ctx context.Context, sys Sys, opt Options) error {
	if _, err := runCmd(ctx, sys, StepUpgrade, apt("update")); err != nil {
		return err
	}
	_, err := runCmd(ctx, sys, StepUpgrade, apt("-y", "full-upgrade"))
	return err
}

func stepKernel(ctx context.Context, sys Sys, opt Options) error {
	_, err := runCmd(ctx, sys, StepKernel, apt("install", "-y", "proxmox-default-kernel"))
	return err
}

func stepPackages(ctx context.Context, sys Sys, opt Options) error {
	hn, err := runCmd(ctx, sys, StepPackages, Cmd{Name: "hostname"})
	if err != nil {
		return err
	}
	sel := "postfix postfix/main_mailer_type select Local only\npostfix postfix/mailname string " + strings.TrimSpace(hn) + "\n"
	if _, err := runCmd(ctx, sys, StepPackages, Cmd{Name: "debconf-set-selections", Stdin: sel}); err != nil {
		return err
	}
	_, err = runCmd(ctx, sys, StepPackages, apt("install", "-y", "proxmox-ve", "postfix", "open-iscsi", "chrony"))
	return err
}

func stepNetworking(ctx context.Context, sys Sys, opt Options) error {
	active, e1 := sys.Run(ctx, Cmd{Name: "systemctl", Args: []string{"is-active", "networking.service"}})
	enabled, e2 := sys.Run(ctx, Cmd{Name: "systemctl", Args: []string{"is-enabled", "networking.service"}})
	if e1 == nil && e2 == nil && strings.TrimSpace(active) == "active" && strings.TrimSpace(enabled) == "enabled" {
		return nil
	}
	if _, err := runCmd(ctx, sys, StepNetworking, Cmd{Name: "systemctl", Args: []string{"enable", "--now", "networking.service"}}); err != nil {
		return err
	}
	notify(opt, "networking.service stond uit en is ingeschakeld en gestart")
	return nil
}

func stepCleanup(ctx context.Context, sys Sys, opt Options) error {
	cmds := []Cmd{
		apt("remove", "-y", "linux-image-amd64", "linux-image-6.12*"),
		apt("remove", "-y", "os-prober"),
		{Name: "update-grub"},
	}
	for _, c := range cmds {
		if _, err := runCmd(ctx, sys, StepCleanup, c); err != nil {
			return err
		}
	}
	return nil
}

func stepBridge(ctx context.Context, sys Sys, opt Options) error {
	if _, err := sys.Run(ctx, Cmd{Name: "ip", Args: []string{"link", "show", "vmbr0"}}); err == nil {
		return nil
	}
	n, err := primaryNet(ctx, sys, StepBridge)
	if err != nil {
		return err
	}
	bak := InterfacesPath + ".fosyx-bak"
	old, rerr := sys.ReadFile(InterfacesPath)
	had := rerr == nil
	if had {
		if err := sys.WriteFile(bak, old, 0o644); err != nil {
			return err
		}
	}
	if err := sys.WriteFile(InterfacesPath, []byte(BuildInterfaces(n)), 0o644); err != nil {
		return err
	}
	if _, err := runCmd(ctx, sys, StepBridge, Cmd{Name: "ifreload", Args: []string{"-a"}}); err != nil {
		if had {
			_ = sys.WriteFile(InterfacesPath, old, 0o644)
		} else {
			_ = sys.Remove(InterfacesPath)
		}
		return err
	}
	return nil
}
