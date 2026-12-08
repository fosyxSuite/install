# bundle
Offline-bundel voor `app install --offline --bundle PAD`: een tar met `manifest.json` en de artefacten.

- Manifest: `{"versie":1,"bestanden":[{"soort":"template|core|dbm","pad":"…","sha256":"<64 hex>","grootte":N}]}`.
- Verplicht: minstens één bestand per soort (template, core, dbm). Elk pad is uniek, relatief en zonder `..`.
- `VerifyBundle` leest de tar één keer, hasht elk bestand en vergelijkt met het manifest.
- Beschadigd: ontbrekend manifest, ongeldige tar, ontbrekend bestand, andere som of andere grootte.
- Extra bestanden in de tar die niet in het manifest staan, worden genegeerd.
- Rapport (`Report`) heeft `ok`, `versie`, `items` (per bestand ok/reden) en `fout` (structuurfout).
- Geen database, geen netwerk, geen tijd; alleen `io.Reader` in.
- `MakeBundle` bouwt een bundel (voor tests en later `app bundle create`).
- De CLI-bedrading staat in features/cli/bundle*.go; internetcontrole overslaan in hosts.SkipInternet.
