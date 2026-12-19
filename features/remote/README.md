# remote
Installeert Proxmox VE en daarna FosyxCore op een Debian 13-host via SSH (story #3972).
- `ParseConnString`: `user@host[:poort]`, poort standaard 22, alleen IPv4/hostnaam.
- Het wachtwoord leeft alleen in `RemoteSys`/`SudoSSH` (geheugen). Het gaat als eerste regel via stdin naar `sudo -S -p ''`, nooit in argv.
- `RemoteSys` implementeert `pvelocal.Sys`: dezelfde stappen als lokaal (#3971), de staat staat op de doelhost.
- `Install` draait `pvelocal.Run` opnieuw na elke herstart. Eerst wachten op SSH (max 10 min, `WaitForSSH`), dan door bij de eerste niet-voltooide stap.
- De hervat-eenheid gebruikt `ResumeExe` (/bin/true): het hervatten gebeurt door de installer zelf, niet door systemd.
- `Verify`: de Proxmox-versie begint met pve-manager/9 en vmbr0 heeft een IPv4-adres. Beide draaien via de SSH-verbinding op de doelhost.
- `FakeConn` is de nepverbinding voor tests en `--adapter fake`; `RealConn` gebruikt `adapters.RealSSH`.
- Fouten noemen host, poort en oorzaak (`ExplainConnectError`); het wachtwoord komt er nooit in.
- Tests: `TestVerifyRunsOnTargetHost` en `TestInstallEnablesNetworkingService` (nepdoelhost via FakeConn).

## Verificatie op de testomgeving
Alle commando's hieronder draaien op de DOELHOST (Debian 13) ná de SSH-installatie (`app install`), via `ssh <doelhost> '<commando>'`.
- Verificatie: `ssh <doelhost> 'test ! -e /etc/apt/sources.list.d/proxmox.sources && echo schoon'` (na een afgebroken run: 'schoon')
- Verificatie: `ssh <doelhost> hostname --ip-address` (IPv4-adres, niet 127.0.1.1)
- Verificatie: `ssh <doelhost> cat /etc/apt/sources.list.d/proxmox.sources` en `sha256sum /usr/share/keyrings/proxmox-archive-keyring.gpg`
- Verificatie: `ssh <doelhost> dpkg -l os-prober linux-image-amd64` (niet geïnstalleerd) en `ip -4 addr show vmbr0`
- Doelhost, via SSH, na de installatie: `systemctl is-enabled networking.service` geeft 'enabled'
- Doelhost, via SSH, na de installatie: `systemctl is-active networking.service` geeft 'active' (verwacht resultaat: enabled en active)
- Doelhost, via SSH, na de installatie: `pveversion` geeft een regel die begint met 'pve-manager/9'
- Verificatie: `pct list` (Core running) en `curl -s http://<container-IPv4>/health`
- Verificatie: `ps -eo args | grep -c '<wachtwoord>'` geeft 0 op beide machines

Let op: `networking.service` en `pveversion` draaien niet op de buildmachine, alleen op de doelhost via SSH na de installatie (verwacht: enabled, pve-manager/9).

In de geautomatiseerde test gebeurt dit via de nepverbinding (FakeConn), zonder echte host; echt draaien op een Debian 13-host is handmatig.
