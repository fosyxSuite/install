package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

// Vaste waarden van de registratie van de Proxmox-host in Core.
const (
	CoreTokenUser       = "root@pam"
	CoreTokenName       = "fosyx-core"
	CoreTokenID         = "root@pam!fosyx-core"
	CoreRole            = "FosyxCore"
	CoreHostPort        = 8006
	HostStatusConnected = "verbonden"
)

// CoreTokenPrivileges zijn precies de rechten die Core nodig heeft (rol FosyxCore).
var CoreTokenPrivileges = []string{
	"VM.Allocate", "VM.Audit", "VM.PowerMgmt",
	"VM.Config.CDROM", "VM.Config.CPU", "VM.Config.Cloudinit", "VM.Config.Disk",
	"VM.Config.HWType", "VM.Config.Memory", "VM.Config.Network", "VM.Config.Options",
	"Datastore.Audit", "Datastore.AllocateSpace",
	"Sys.Audit",
}

// pveumTokenListArgv: controleren of het token bestaat.
func pveumTokenListArgv() []string {
	return []string{"pveum", "user", "token", "list", CoreTokenUser, "--output-format", "json"}
}

// pveumTokenRemoveArgv: het token verwijderen.
func pveumTokenRemoveArgv() []string {
	return []string{"pveum", "user", "token", "remove", CoreTokenUser, CoreTokenName}
}

// pveumRoleArgv: verb is "add" of "modify".
func pveumRoleArgv(verb string) []string {
	privs := ""
	for i, p := range CoreTokenPrivileges {
		if i > 0 {
			privs += ","
		}
		privs += p
	}
	return []string{"pveum", "role", verb, CoreRole, "--privs", privs}
}

// pveumTokenAddArgv: het token aanmaken met privilege separation.
func pveumTokenAddArgv() []string {
	return []string{"pveum", "user", "token", "add", CoreTokenUser, CoreTokenName,
		"--privsep", "1", "--output-format", "json"}
}

// pveumACLArgv: de rol aan het token koppelen op pad "/".
func pveumACLArgv() []string {
	return []string{"pveum", "acl", "modify", "/", "--tokens", CoreTokenID, "--roles", CoreRole}
}

// CoreHost is een host zoals Core hem toont onder Hosts.
type CoreHost struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Port    int    `json:"port"`
	Status  string `json:"status"` // "verbonden" als Core de host bereikt
}

// CoreHostInput is wat de installer aan Core doorgeeft. TokenSecret komt nooit in tekst.
type CoreHostInput struct {
	Name        string
	Address     string
	Port        int
	TokenID     string
	TokenSecret string
}

// String en GoString tonen nooit het token.
func (i CoreHostInput) String() string {
	return fmt.Sprintf("host %s %s:%d", i.Name, i.Address, i.Port)
}
func (i CoreHostInput) GoString() string { return i.String() }

// CoreHosts is de Core-API (als admin van Core) voor hosts.
type CoreHosts interface {
	ListHosts(ctx context.Context) ([]CoreHost, error)
	AddHost(ctx context.Context, in CoreHostInput) error
}

// HostTokens beheert het API-token `fosyx-core` op de Proxmox-host (pveum).
type HostTokens interface {
	TokenExists(ctx context.Context) (bool, error)
	DeleteToken(ctx context.Context) error
	// CreateToken maakt rol, ACL en token (privilege separation aan); geeft tokenID en geheim.
	CreateToken(ctx context.Context) (tokenID, secret string, err error)
}

// Scenario's van FakeRegistry.
const (
	RegistryOK           = "ok"
	RegistryTokenFails   = "token-faalt"
	RegistryAddFails     = "registratie-faalt"
	RegistryCELimit      = "ce-limiet"      // Core heeft al een host met een ander adres
	RegistryTokenExists  = "token-bestaat"  // token bestaat, host niet
	RegistryDisconnected = "niet-verbonden" // host wordt geregistreerd maar blijft onbereikbaar
)

// HostPost is de vastgelegde POST-body naar Core; token_secret is altijd "***".
type HostPost struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	Port        int    `json:"port"`
	TokenID     string `json:"token_id"`
	TokenSecret string `json:"token_secret"`
}

type registryState struct {
	Hosts []CoreHost `json:"hosts"`
	Token bool       `json:"token"`
	Role  bool       `json:"role"`
	Pveum [][]string `json:"pveum"`
	Posts []HostPost `json:"posts"`
}

// FakeRegistry is de nepimplementatie van CoreHosts én HostTokens. Met een pad bewaart
// hij zijn toestand in een JSON-bestand (zodat een tweede run hem terugziet).
type FakeRegistry struct {
	scenario string
	path     string
	st       registryState
	calls    []string
}

// NewFakeRegistry maakt de nep; leeg scenario = ok; path "" = alleen in het geheugen.
func NewFakeRegistry(scenario, path string) (*FakeRegistry, error) {
	switch scenario {
	case "", RegistryOK, RegistryTokenFails, RegistryAddFails, RegistryCELimit, RegistryTokenExists, RegistryDisconnected:
	default:
		return nil, fmt.Errorf("onbekend registratiescenario %q", scenario)
	}
	f := &FakeRegistry{scenario: scenario, path: path}
	if !f.load() {
		f.seed()
	}
	return f, nil
}

func (f *FakeRegistry) load() bool {
	if f.path == "" {
		return false
	}
	data, err := os.ReadFile(f.path)
	if err != nil {
		return false
	}
	return json.Unmarshal(data, &f.st) == nil
}

func (f *FakeRegistry) seed() {
	switch f.scenario {
	case RegistryCELimit:
		f.st.Hosts = []CoreHost{{ID: 1, Name: "andere-host", Address: "10.9.9.9", Port: CoreHostPort, Status: HostStatusConnected}}
	case RegistryTokenExists:
		f.st.Token = true
	}
}

func (f *FakeRegistry) save() {
	if f.path == "" {
		return
	}
	if data, err := json.Marshal(f.st); err == nil {
		_ = os.WriteFile(f.path, data, 0o600)
	}
}

// Calls geeft de aanroepen in volgorde (zonder argumenten, dus zonder geheim).
func (f *FakeRegistry) Calls() []string { return append([]string(nil), f.calls...) }

// Commands geeft de vastgelegde pveum-argv, precies zoals de echte adapter ze draait.
func (f *FakeRegistry) Commands() [][]string {
	out := make([][]string, len(f.st.Pveum))
	for i, c := range f.st.Pveum {
		out[i] = append([]string(nil), c...)
	}
	return out
}

// Posts geeft de vastgelegde POST-bodies naar Core (token_secret = "***").
func (f *FakeRegistry) Posts() []HostPost { return append([]HostPost(nil), f.st.Posts...) }

func (f *FakeRegistry) record(argv []string) {
	f.st.Pveum = append(f.st.Pveum, argv)
}

// ListHosts geeft een kopie van de hosts.
func (f *FakeRegistry) ListHosts(ctx context.Context) ([]CoreHost, error) {
	f.calls = append(f.calls, "list-hosts")
	return append([]CoreHost(nil), f.st.Hosts...), ctx.Err()
}

// AddHost voegt de host toe (status verbonden, of niet verbonden in dat scenario).
func (f *FakeRegistry) AddHost(ctx context.Context, in CoreHostInput) error {
	f.calls = append(f.calls, "add-host")
	f.st.Posts = append(f.st.Posts, HostPost{Name: in.Name, Address: in.Address, Port: in.Port,
		TokenID: in.TokenID, TokenSecret: "***"})
	if f.scenario == RegistryAddFails {
		f.save()
		return fmt.Errorf("Core weigerde de host %s:%d (HTTP 500)", in.Address, in.Port)
	}
	status := HostStatusConnected
	if f.scenario == RegistryDisconnected {
		status = "niet verbonden"
	}
	f.st.Hosts = append(f.st.Hosts, CoreHost{ID: int64(len(f.st.Hosts) + 1), Name: in.Name, Address: in.Address, Port: in.Port, Status: status})
	f.save()
	return ctx.Err()
}

// TokenExists meldt of het token bestaat.
func (f *FakeRegistry) TokenExists(ctx context.Context) (bool, error) {
	f.calls = append(f.calls, "token-exists")
	f.record(pveumTokenListArgv())
	f.save()
	return f.st.Token, ctx.Err()
}

// DeleteToken verwijdert het token.
func (f *FakeRegistry) DeleteToken(ctx context.Context) error {
	f.calls = append(f.calls, "delete-token")
	f.record(pveumTokenRemoveArgv())
	f.st.Token = false
	f.save()
	return ctx.Err()
}

// CreateToken maakt het token; faalt in scenario token-faalt.
func (f *FakeRegistry) CreateToken(ctx context.Context) (string, string, error) {
	f.calls = append(f.calls, "create-token")
	verb := "add"
	if f.st.Role {
		verb = "modify"
	}
	f.record(pveumRoleArgv(verb))
	f.st.Role = true
	if f.scenario == RegistryTokenFails {
		f.save()
		return "", "", fmt.Errorf("pveum user token add is mislukt (exitcode 255)")
	}
	f.record(pveumTokenAddArgv())
	f.record(pveumACLArgv())
	f.st.Token = true
	f.save()
	return CoreTokenID, "fake-token-secret-0001", ctx.Err()
}
