package cli

import (
	"errors"
	"flag"
	"net"
	"strings"

	"fosyxinstaller/features/adapters"
)

// realFlags zijn de vlaggen van `app install` voor de echte adapter. Geheimen staan hier
// nooit in: het API-token komt uit FOSYX_PVE_TOKEN, de SSH-sleutel is een bestandspad.
type realFlags struct {
	address, port                      *string // Proxmox-API: --address, --port
	sshAddr, sshUser, sshKey, sshPrint *string // --ssh-address, --ssh-user, --ssh-key, --ssh-fingerprint
	sshPort, hostkeyPrint              *string // --ssh-port, --hostkey-fingerprint (zelfde als --ssh-fingerprint)
}

// realOpts is wat uit realFlags en de omgeving volgt.
type realOpts struct {
	Address string              // Proxmox-adres (host, host:poort of URL); leeg = niets gekozen
	SSH     *adapters.SSHTarget // nil = geen SSH-gegevens opgegeven
}

// addRealFlags registreert de vlaggen op fs.
func addRealFlags(fs *flag.FlagSet) realFlags {
	return realFlags{
		address:      fs.String("address", "", ""),
		port:         fs.String("port", "", ""),
		sshAddr:      fs.String("ssh-address", "", ""),
		sshUser:      fs.String("ssh-user", "", ""),
		sshKey:       fs.String("ssh-key", "", ""),
		sshPrint:     fs.String("ssh-fingerprint", "", ""),
		sshPort:      fs.String("ssh-port", "", ""),
		hostkeyPrint: fs.String("hostkey-fingerprint", "", ""),
	}
}

// joinAddress zet address en port samen; zonder port of met een URL/host:poort blijft address.
func joinAddress(address, port string) string {
	if address == "" || port == "" || strings.Contains(address, "://") {
		return address
	}
	if _, _, err := net.SplitHostPort(address); err == nil {
		return address
	}
	return net.JoinHostPort(strings.Trim(address, "[]"), port)
}

// sshAddrFor geeft het SSH-adres (host:poort).
// Is explicit gevuld, dan is dat het antwoord. Anders: de host van address (zonder schema
// "https://", zonder poort, zonder pad) plus ":22". IPv6 wordt met net.JoinHostPort gezet.
func sshAddrFor(address, explicit string) string {
	if explicit != "" {
		return explicit
	}
	host := address
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	if i := strings.IndexAny(host, "/?#"); i >= 0 {
		host = host[:i]
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	} else if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	return net.JoinHostPort(host, "22")
}

// withSSHPort vervangt de poort van een host:poort-adres door port (leeg = ongewijzigd).
func withSSHPort(addr, port string) string {
	if port == "" {
		return addr
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	return net.JoinHostPort(host, port)
}

// resolve combineert vlaggen en omgeving (vlag wint):
//   - Address = joinAddress(--address, --port); leeg -> fallbackHost.
//   - Vingerafdruk: --ssh-fingerprint, --hostkey-fingerprint of FOSYX_SSH_FINGERPRINT.
//     Poort: --ssh-port of FOSYX_SSH_PORT. Sleutelpad: --ssh-key of FOSYX_SSH_KEY.
//   - Geen sleutelpad, geen vingerafdruk en geen poort: SSH = nil, geen fout.
//   - Anders SSHTarget{Addr: withSSHPort(sshAddrFor(Address, --ssh-address of FOSYX_SSH_ADDRESS), poort),
//     User: --ssh-user of "root", PrivateKeyPEM: bestandsinhoud (leeg zonder sleutelpad:
//     NewSetSSH maakt dan een tijdelijke sleutel), Fingerprint}.
//   - Fouten (nooit de sleutelinhoud): sleutelbestand onleesbaar ("SSH-sleutel is niet leesbaar");
//     vingerafdruk ontbreekt (noem "--ssh-fingerprint" en "FOSYX_SSH_FINGERPRINT").
func (f realFlags) resolve(getenv func(string) string, readFile func(string) ([]byte, error), fallbackHost string) (realOpts, error) {
	pick := func(envName string, flagVals ...*string) string {
		for _, v := range flagVals {
			if v != nil && *v != "" {
				return *v
			}
		}
		return getenv(envName)
	}

	address := joinAddress(deref(f.address), deref(f.port))
	if address == "" {
		address = fallbackHost
	}
	ro := realOpts{Address: address}

	keyPath := pick("FOSYX_SSH_KEY", f.sshKey)
	port := pick("FOSYX_SSH_PORT", f.sshPort)
	fingerprint := pick("FOSYX_SSH_FINGERPRINT", f.sshPrint, f.hostkeyPrint)
	if keyPath == "" && port == "" && fingerprint == "" {
		return ro, nil
	}

	var pem []byte
	if keyPath != "" {
		var err error
		if pem, err = readFile(keyPath); err != nil {
			return realOpts{}, errors.New("SSH-sleutel is niet leesbaar")
		}
	}
	if fingerprint == "" {
		return realOpts{}, errors.New("SSH-hostsleutel moet bevestigd zijn: geef --ssh-fingerprint of FOSYX_SSH_FINGERPRINT op")
	}

	user := deref(f.sshUser)
	if user == "" {
		user = "root"
	}
	addr := sshAddrFor(address, pick("FOSYX_SSH_ADDRESS", f.sshAddr))
	ro.SSH = &adapters.SSHTarget{
		Addr:          withSSHPort(addr, port),
		User:          user,
		PrivateKeyPEM: pem,
		Fingerprint:   fingerprint,
	}
	return ro, nil
}

// deref geeft de waarde van een optionele vlag-pointer, of "" als die nil is.
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
