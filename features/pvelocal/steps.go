package pvelocal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// LoadState leest de voortgang; een ontbrekend of kapot bestand geeft een lege State.
func LoadState(sys Sys) State {
	var st State
	data, err := sys.ReadFile(StatePath)
	if err != nil || json.Unmarshal(data, &st) != nil {
		return State{}
	}
	return st
}

func saveState(sys Sys, st State) error {
	data, _ := json.Marshal(st)
	return sys.WriteFile(StatePath, data, 0o600)
}

func (s State) has(step string) bool {
	for _, d := range s.Done {
		if d == step {
			return true
		}
	}
	return false
}

// SourcesFile is de deb822-inhoud van proxmox.sources.
func SourcesFile() string {
	return "Types: deb\nURIs: http://download.proxmox.com/debian/pve\nSuites: trixie\n" +
		"Components: pve-no-subscription\nSigned-By: " + KeyringPath + "\n"
}

// VerifyKeyring vergelijkt de sha256 van data met KeyringSHA.
func VerifyKeyring(data []byte) error {
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != KeyringSHA {
		return errors.New("sha256 van de Proxmox-archive-keyring klopt niet; installatie gestopt")
	}
	return nil
}

// ResumeUnit is de tijdelijke systemd-eenheid die de installer na de herstart hervat.
func ResumeUnit(exe string) string {
	return "[Unit]\nDescription=Fosyx installer hervatten na herstart\nAfter=network-online.target\n" +
		"Wants=network-online.target\n\n[Service]\nType=oneshot\nExecStart=" + exe +
		" proxmox install --resume\n\n[Install]\nWantedBy=multi-user.target\n"
}

// runCmd voert een commando uit en zet een fout om in een StepError.
func runCmd(ctx context.Context, sys Sys, step string, c Cmd) (string, error) {
	out, err := sys.Run(ctx, c)
	if err != nil {
		cmd := strings.TrimSpace(c.Name + " " + strings.Join(c.Args, " "))
		return out, &StepError{Step: step, Cmd: cmd, Line: lastLine(err.Error())}
	}
	return out, nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func apt(args ...string) Cmd {
	return Cmd{Name: "apt-get", Args: args, Env: map[string]string{"DEBIAN_FRONTEND": "noninteractive"}}
}

func fileExists(sys Sys, path string) bool {
	_, err := sys.ReadFile(path)
	return err == nil || !errors.Is(err, os.ErrNotExist)
}

func notify(opt Options, msg string) {
	if opt.Progress != nil {
		opt.Progress(msg)
	}
}

func equalBytes(a, b []byte) bool { return bytes.Equal(a, b) }

var _ = fmt.Sprintf
