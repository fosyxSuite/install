# Secrets

`NewService()` laadt een AES-256-sleutel uit `APP_MASTER_KEY` als hex of standaard-base64, met of zonder padding.
Is de variabele afwezig, dan gebruikt de service `DATA_DIR/master.key` met 32 ruwe sleutelbytes.
Bij een lege `DATA_DIR` gebruikt de service `os.UserConfigDir()/fosyxinstaller`.
Het sleutelbestand wordt atomair aangemaakt en hergebruikt bij volgende starts.
Op Unix heeft het bestand modus `0600`. Op Windows moet de gegevensmap alleen voor de gebruiker toegankelijk zijn.
`Encrypt` bewaart de willekeurige nonce vóór de GCM-ciphertekst met authenticatietag.
`Decrypt` geeft pas na geslaagde authenticatie de klaartekst terug. Foutmeldingen bevatten uitsluitend vaste tekst.
`ValidateName` accepteert ASCII-letters, cijfers, punt, koppelteken en underscore. De lege naam, `.` en `..` zijn ongeldig.
Open de lokale database met `platform.OpenDB` en voer `platform.Migrate` uit vóór `NewRepository`.
`Set` bewaart alleen de versleutelde waarde en behoudt de aanmaakdatum bij overschrijven.
`List` geeft naam en aanmaakdatum terug, alfabetisch op naam. De datum is in UTC.
`Reveal` is voor interne Go-aanroepen. Een geldige maar onbekende naam geeft `ErrSecretNotFound`.
