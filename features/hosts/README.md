# hosts
Registreert een bestaande Proxmox-host (naam, adres, poort, authenticatie) in de lokale SQLite-tabel `hosts`.
- De tabel bestaat al (001_init.sql: id, naam, adres, tenant_id); migrations/hosts.sql voegt kolommen toe. Kolommen heten `naam` en `adres`.
- Authenticatie: `token` (TOKEN-ID + geheim) of `ssh` (sleutel). Het geheim gaat via `SecretStore` (secrets.Repository) onder de naam `host-<naam>-<auth>`; de tabel bewaart alleen die naam.
- Community-editie: precies één host (ErrHostLimit). Dubbele naam geeft ErrHostExists (gecontroleerd vóór de limiet).
- Add: valideren, dubbele naam, limiet, geheim opslaan, rij invoegen. Mislukt de rij, dan wordt het geheim verwijderd; mislukt het geheim, dan komt er geen rij.
- Remove: eerst geheim verwijderen (idempotent), dan de rij. Onbekende naam: ErrHostNotFound.
- Geheimen staan nooit in Host, fouten of uitvoer.
