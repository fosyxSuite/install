# adapters
Proxmox en SSH achter interfaces, zodat de installer zonder echte host te testen is.

- `ProxmoxClient`: versie, rechten, opslag, bridges, LXC maken/starten/stoppen/verwijderen/status, commando in container.
- `SSHClient`: verbinden (met vastgezette hostsleutel), vingerafdruk ophalen, commando uitvoeren.
- Echt: Proxmox API met token (`real_proxmox.go`, `real_status.go`), SSH via golang.org/x/crypto/ssh (`real_ssh.go`).
- Nep (`fake.go`): geen netwerk; fouten per stap via een scenario (JSON-bestand of ingebouwde naam).
- `PersistentFake` (`fake_persist.go`): nephost die zijn containers bewaart in `fake-host.json` (naast de database),
  zodat de toestand tussen aparte `app`-aanroepen blijft. Verwijder daaruit een container om hem "van de host" te halen.
- Scenario-JSON: `{"name":"x","version":"6.4-1","privileges":["Sys.Audit"],"fail":{"version":"melding"},"rollback_on_failure":false}`.
- Stappen voor `fail`: version, permissions, storage, bridges, create, start, stop, delete, exec, ssh_connect, ssh_run, database.
- Ingebouwd (`ScenarioNames()`): database-faalt, rechten-ontbreken, rollback-faalt, terugdraaien-faalt, verbinding-mislukt, versie-te-oud.
- `terugdraaien-faalt` (alias `rollback-faalt`): database en `delete` falen, met `rollback_on_failure`: `app install` draait na de
  fout alles terug, en dat terugdraaien mislukt zelf. Zonder die vlag (bv. `database-faalt`) blijven geslaagde stappen staan.
- Keuze: `--adapter fake|real` of APP_ADAPTER (standaard real); scenario via `--scenario` of APP_SCENARIO.
- Minimale Proxmox-versie: 8.0. Geheimen komen nooit in uitvoer of foutmeldingen.
- Exitcodes: 0 ok, 1 fout, 2 verkeerd gebruik (`ExitCode`).
