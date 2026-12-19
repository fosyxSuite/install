# Verificatie: tijdelijk API-token bij `install --config` (story #7625)

Uitvoeren op de testomgeving (Proxmox-host), als root, zonder `FOSYX_PVE_TOKEN`, `--token-id` en `--address`.

Verificatie: `app install --config /root/fosyx-install.json --yes; echo "exit=$?"` toont `exit=0`.

Verificatie: `pveum user token list root@pam --output-format json` toont geen token met de naam `fosyx-installer-*`.

Verificatie: `pct list` toont de nieuwe Core-container (en `core-db`).

Verificatie: `grep -r "$(pveum user token list root@pam --output-format json | head -c 0)" /var/lib 2>/dev/null` hoeft niet; het token-geheim komt niet in stdout of stderr van de installer voor.
