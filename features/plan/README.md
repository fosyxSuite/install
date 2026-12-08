# plan
Pure validatie van plankeuzes voor de installatie van Fosyx Core. Geen opslag, geen adapter, nog geen CLI.

- `Keuzes`: Host, Opslag, Bridge, DHCP, IP (CIDR), Gateway, Naam, Domein.
- `ValidateNaam`: hostnaam-regels (RFC 1123): 1-63 tekens, letters/cijfers/koppelteken, geen koppelteken aan begin of eind.
- `ValidateDomein`: geldige DNS-naam (labels volgens dezelfde regels, totaal max 253 tekens).
- `ValidateNetwerk`: met DHCP zijn IP en gateway niet toegestaan; zonder DHCP zijn IP in CIDR en een gateway in hetzelfde subnet verplicht.
- Alle fouten omwikkelen `adapters.ErrUsage` (exitcode 2) en zeggen wat de bedoeling is,
  bv. "verwacht IP in CIDR-notatie, zoals 192.168.1.50/24".
