# Verificatie: host registreren in Core

Uit te voeren op de testomgeving na `app install --config <bestand> --yes`:

- Verificatie: `pveum user token list root@pam --output-format json` toont precies één token `fosyx-core` met privsep 1 (ook na een tweede run).
- Verificatie: `pveum acl list` toont de rol `FosyxCore` voor `root@pam!fosyx-core`.
- Verificatie: `GET /api/v1/hosts` op Core (als admin) geeft 200 met precies één host: het adres van de Proxmox-host, poort 8006, status `verbonden`.
- Verificatie: `app install --json` bevat `host_registered=true`.
- Verificatie bij een mislukte registratie: `pct status <id>` geeft `running` en `GET /api/v1/hosts` toont nog het oorspronkelijke aantal.
EOF_NOTE: het token staat nergens in uitvoer, logboek of procesargumenten.
