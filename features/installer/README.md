# installer: stappen, hervatten en terugdraaien

Een installatie is een lijst `Step`s: `Run` (geeft `Created`: wat de installer zelf aanmaakte), `Undo` (idempotent)
en optioneel `Check` (stap-controle: is het resultaat op de host nog in orde?).

- `Resume` is wat `app install` gebruikt: stappen die een eerder `Prior` hebben met `Done` én een geslaagde `Check`
  worden overgeslagen (`already_done`). Draait één stap opnieuw, dan draaien ook alle latere stappen opnieuw.
- Bij een fout blijven voltooide stappen STAAN; alleen de mislukte stap ruimt zijn eigen aanmaaksel op.
  Zo vervolgt een nieuwe run bij de eerste niet-geslaagde stap. Een stap zonder `Prior` (bv. een container van
  de host zelf) wordt nooit overgenomen of aangeraakt.
- Onderbreken (ctx geannuleerd) stopt tussen stappen: `Interrupted`, de rest `skipped`, `OnStep` bewaart de toestand.
- `UndoPrevious` (voor `--restart`) draait terug wat eerdere runs maakten, in omgekeerde volgorde.
- `Execute` draait bij een fout ALLES terug (volledige rollback); `Rollback` werkt ook na annulering.
- Faalt een `Undo`, dan gaat de rest door; de fout staat per stap in `RollbackError`.
- `NewInstallSteps`: create → start → database op `adapters.ProxmoxClient`; scenario `database-faalt` laat de databasestap falen.
- Geen CLI-uitvoer in deze feature.
