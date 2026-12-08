# Status

`app status` toont hoeveel installaties in de lokale SQLite-database staan.
`DB_DSN=sqlite:<pad>` heeft voorrang. Anders gebruikt het commando `DATA_DIR/app.db`.
Zonder beide instellingen gebruikt het commando `app/app.db` onder `os.UserConfigDir()`.
De bovenliggende map wordt aangemaakt en de ingebedde migraties draaien bij elke uitvoering.
`app status --json` geeft `{"installaties":[]}` bij nul en `{"aantal":n}` bij een positief aantal.
Fouten gaan naar stderr met exitcode 1.

Hervatten: `Repository` (`repository.go`) bewaart per installatie de config (alleen verwijzingen, nooit geheimen),
het adapter, de toestand (`running`, `done`, `failed`, `interrupted`) en per stap `done`, `made` en `vmid`
(tabellen `installaties` en `stappen`, migratie `002_resume.sql`). `Latest` geeft de nieuwste hervatbare installatie.
