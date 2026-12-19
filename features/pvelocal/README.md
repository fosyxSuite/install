# pvelocal

Installeert Proxmox VE 9 headless op deze kale Debian 13 (trixie) en laat daarna Core installeren.
- Stappen (types.go: Steps): hosts, repository, upgrade, kernel, reboot, packages, networking, cleanup, bridge.
- Voortgang staat in /var/lib/fosyx-installer/pve-install.json; voltooide stappen worden nooit herhaald.
- Na `reboot` start een tijdelijke systemd-eenheid `app proxmox install --resume`; die ruimt zichzelf op.
- Geen wachtwoorden: alles draait non-interactief (postfix 'local only' via debconf).
- Keyring wordt gedownload en op sha256 gecontroleerd vóór proxmox.sources bestaat.
- Fout = StepError met stap, commando en laatste foutregel; opnieuw starten hervat bij die stap.
- Alles gaat via de interface Sys (testbaar met een nep); RealSys gebruikt os/exec.
- logic.go is puur; run.go voert de stappen uit.
- Verificatie per criterium (commando's op de nephost): zie VERIFICATIE.md.
