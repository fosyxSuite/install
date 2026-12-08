# update

Werkt een bestaande Fosyx Core bij via `adapters.CoreUpdater`.

- Volgorde: momentopname → bijwerken → gezondheidscontrole (dezelfde als Core zelf).
- Faalt bijwerken of de controle, dan wordt teruggezet naar de momentopname; de oorzaak blijft zichtbaar.
- Faalt ook het terugzetten, dan is de status `rollback_failed` met een aparte waarschuwing.
- Is de huidige versie gelijk aan of nieuwer dan de laatste, dan gebeurt er niets (`up_to_date`).
- Dry-run bouwt alleen een Plan (huidige versie, nieuwe versie, stappen) en verandert niets.
- Logica is puur (`logic.go`); alleen `Apply` roept de adapter aan.
- Alleen de nephost; de echte adapter bestaat nog niet.
- Audit/logging: na FosyxLog.
