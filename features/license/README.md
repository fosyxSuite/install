# license
Optionele Enterprise-licentiesleutel, offline te verifiëren met ed25519 (standaardbibliotheek).
- Sleutelvorm: `base64url(payload-JSON) "." base64url(handtekening)`; payload `{"customer","expires":"JJJJ-MM-DD","max_nodes"}`.
- De publieke sleutel komt uit `APP_LICENSE_PUBKEY` (hex, 32 bytes). Zonder sleutel of met ongeldige sleutel: community (1 host).
- De vervaldatum geldt tot en met die dag (UTC).
- Opslag: tabel `license` (migrations/license.sql), één rij; `Save` vervangt.
- `Active` leest en verifieert de opgeslagen sleutel; `HostLimit` geeft het aantal toegestane hosts.
- Er zijn geen EE-only functies; alleen het aantal hosts verschilt.
