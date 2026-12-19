# Verificatie per criterium (pvelocal)

LET OP: deze commando's draaien op de kale Debian 13-host na de installatie (handmatige controle), niet op de buildmachine. Op een machine zonder repo-checkout of zonder Proxmox bestaan de bestanden, `pveversion` en de resume-unit niet. De Go-tests (`go test ./features/pvelocal -count=1`) controleren dezelfde criteria op de nephost.

Elke regel 'Verificatie:' is een commando op de nephost (Debian 13, root). Lees het resultaat terug.

## 1. Documentatie
Verificatie: `grep -c '^Verificatie:' features/pvelocal/VERIFICATIE.md`
Verwacht: minstens 6. README.md verwijst naar dit bestand.

## 2. Volledige run (antwoorden no en yes)
Verificatie: `pveversion`
Verwacht: begint met `pve-manager/9`.
Verificatie: `ip -br link show vmbr0`
Verwacht: toont de bridge vmbr0.
Verificatie: `bridge link`
Verwacht: de primaire netwerkkaart is lid van vmbr0.
Verificatie: `pct list`
Verwacht: de Core-container staat op running.
Verificatie: `curl -fs -o /dev/null -w '%{http_code}' http://<IPv4 container>/health`
Verwacht: 200 (installer-exitcode 0).

## 3. Antwoord no of geen root
Verificatie: `test ! -e /etc/apt/sources.list.d/proxmox.sources; echo $?`
Verwacht: 0.
Verificatie: `dpkg -l proxmox-ve`
Verwacht: niet geïnstalleerd (no: exitcode 0; geen root: melding dat root nodig is, exitcode 1).

## 4. /etc/hosts herstellen
Verificatie: `hostname --ip-address`
Verwacht: het primaire IPv4-adres (geen 127.x).
Verificatie: `grep "$(hostname)" /etc/hosts`
Verwacht: regel met dat adres.

## 5. Foute keyring-sha256
Verificatie: `test ! -e /etc/apt/sources.list.d/proxmox.sources; echo $?`
Verwacht: 0 (installer eindigde met exitcode 1).
Verificatie: `sha256sum /usr/share/keyrings/proxmox-archive-keyring.gpg`
Verwacht: de uitkomst staat niet in de geaccepteerde waarden van de installer (KeyringSHA in types.go).

## 6. Herstart en hervatten
Verificatie: `systemctl list-unit-files 'fosyx-installer-resume*'`
Verwacht: leeg (0 unit files) na afloop.
Verificatie: `uname -r`
Verwacht: bevat `-pve`.

## 7. Pakketten, opruimen en netwerk
Verificatie: `postconf -h inet_interfaces`
Verwacht: loopback-only.
Verificatie: `dpkg -l linux-image-amd64 os-prober`
Verwacht: niet geïnstalleerd.
Verificatie: `systemctl is-active networking`
Verwacht: active.
Verificatie: `systemctl is-enabled networking`
Verwacht: enabled.

## 8. Go-tests
Verificatie: `go test ./features/pvelocal ./features/cli`
Verwacht: ok voor beide pakketten.
