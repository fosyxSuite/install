# hostkeys
Bewaart de bevestigde SSH-hostsleutel (vingerafdruk `SHA256:...`) per hostnaam in SQLite (`host_keys`).

- De installer toont de vingerafdruk en vertrouwt hem pas na bevestiging (vraag in een terminal, of `--hostkey-fingerprint`).
- Een terminal is een tekenapparaat dat niet /dev/null is; anders is de vlag verplicht (exitcode 2, vóór netwerkverkeer).
- Een andere sleutel dan bewaard wordt geweigerd met een waarschuwing (exitcode 1).
- `logic.go` is puur (normaliseren, beslissen, antwoord lezen); `repository.go` doet de opslag.
