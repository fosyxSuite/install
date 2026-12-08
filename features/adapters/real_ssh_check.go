package adapters

import (
	"context"
	"fmt"
	"strings"
)

// CheckSSH controleert ALLEEN LEZEND dat de SSH-verbinding die ExecInLXC gebruikt werkt:
// voer het commando "true" uit via dezelfde SSH-client en verbindingsopzet als ExecInLXC
// (lees real_proxmox.go). Fout: "SSH naar de host niet bereikbaar: <oorzaak>"; nooit een geheim.
func (p *RealProxmox) CheckSSH(ctx context.Context) error {
	if p.SSH == nil {
		return fmt.Errorf("SSH naar de host niet bereikbaar: geen SSH-verbinding geconfigureerd")
	}
	res, err := p.SSH.Run(ctx, "true")
	if err != nil {
		msg := err.Error()
		if p.Secret != "" {
			msg = strings.ReplaceAll(msg, p.Secret, "***")
		}
		return fmt.Errorf("SSH naar de host niet bereikbaar: %s", msg)
	}
	if res.ExitCode != 0 {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = fmt.Sprintf("exitcode %d", res.ExitCode)
		}
		if p.Secret != "" {
			detail = strings.ReplaceAll(detail, p.Secret, "***")
		}
		return fmt.Errorf("SSH naar de host niet bereikbaar: %s", detail)
	}
	return nil
}
