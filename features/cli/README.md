# CLI

`app help`, `app -h` en `app --help` tonen de commandolijst; `-h`/`--help` toont eerst de automatiseringshelp (alle parameters, voorbeelden per pad, exitcodes) op stdout met exitcode 0.
Starten zonder argumenten start de wizard.
Automatisering zonder subcommando: `--yes`, `--mode local|instructions|debian|ssh`, `--ssh user@host[:poort]`, `--ssh-password-file PAD`, `--ssh-password-stdin`, `--json` (help_auto.go).
Een SSH-wachtwoord als gewone vlagwaarde wordt geweigerd (exitcode 2). Ontbrekende of ongeldige parameter: exitcode 2 met de naam en een verwijzing naar `--help`.
Met `--yes` wordt nooit een vraag gesteld.
`app <commando> --help` toont het gebruik en de voorbeelden van dat commando.
`app version --json` geeft een JSON-object met `version`.
`app config validate --config install.json` valideert en `app config show --config install.json` toont de samengevoegde waarden (`--config -` voor stdin, `--json` mogelijk).
`install --config X --yes` start een nieuwe installatie; `app install` vervolgt een onderbroken installatie; `--restart` ruimt eerst op.
Nederlands is de standaard. `APP_LANG=en` kiest Engelse CLI-teksten (de automatiseringshelp is Nederlands).
Exitcodes: 0 gelukt, 1 uitvoeringsfout, 2 verkeerd gebruik. Fouten gaan naar stderr.

## Verificatie van `--help`

De binary staat niet in de repo, dus bouw hem eerst. Je hebt geen host nodig: `--help` verandert niets op het systeem (TestHelpChangesNothingOnDisk).

go build -o fosyx-installer ./cmd/app

./fosyx-installer --help </dev/null

Verwacht: exitcode 0, stderr leeg, geen vragen en geen wizard.
Voorbeeldregels tellen: `./fosyx-installer --help | grep -c '^ *\./fosyx-installer '` geeft minstens 3.
Tests: `go test ./features/cli ./cmd/app -count=1 -run Help`.
