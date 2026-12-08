# CLI

`app help`, `app -h` en starten zonder argumenten tonen de commandolijst.
`app <commando> --help` toont het gebruik en de voorbeelden van dat commando.
`app version --json` geeft een JSON-object met `version`.
`app config validate --config install.json` valideert en `app config show --config install.json` toont de samengevoegde waarden.
Gebruik `--config -` voor stdin. Expliciete vlaggen overschrijven het bestand. Beide commando’s ondersteunen `--json`.
Vereist zijn `host`, `storage`, `bridge`, `name`, `domain`, `admin.username`, `admin.password_ref` en DHCP of een statisch IP-adres.
Gebruik voor `admin.password_ref` bijvoorbeeld `env:FOSYX_ADMIN_PASSWORD`, `file:/pad/naar/geheim` of `secret:fosyx-admin`. De verwijzing wordt nog niet opgelost.
Het bestand is één JSON-object met unieke sleutels. Wachtwoordvelden zijn verboden. [JSON-standaard](https://www.rfc-editor.org/rfc/rfc8259#section-4)
Nederlands is de standaard. `APP_LANG=en` kiest Engelse CLI-teksten.
`host check` gebruikt de bestaande adapters en behoudt hun Nederlandse rapporten en meldingen.
`install --config X --yes` start een nieuwe installatie. Daarna vervolgt `app install` (zonder opties) een mislukte of onderbroken
installatie bij de eerste niet-geslaagde stap en meldt bij een voltooide "Fosyx Core is al geïnstalleerd en gezond" met de URL.
`--restart` ruimt eerst op wat de vorige poging maakte (bevestiging of `--yes`). De toestand staat in de SQLite-database.
Exitcodes zijn 0 voor succes, 1 voor een uitvoeringsfout en 2 voor verkeerd gebruik. Fouten gaan naar stderr.
