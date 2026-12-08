package cli

import (
	"encoding/json"
	"os"
	"strings"
)

// configPathFromArgs geeft de waarde van --config uit args (of "" als die ontbreekt).
func configPathFromArgs(args []string) string {
	for i, a := range args {
		for _, p := range []string{"--config", "-config"} {
			if a == p && i+1 < len(args) {
				return args[i+1]
			}
			if strings.HasPrefix(a, p+"=") {
				return strings.TrimPrefix(a, p+"=")
			}
		}
	}
	return ""
}

// replaceConfigArg geeft een kopie van args waarin de waarde van --config/-config door path is vervangen.
func replaceConfigArg(args []string, path string) []string {
	out := append([]string(nil), args...)
	for i, a := range out {
		for _, p := range []string{"--config", "-config"} {
			if a == p && i+1 < len(out) {
				out[i+1] = path
				return out
			}
			if strings.HasPrefix(a, p+"=") {
				out[i] = p + "=" + path
				return out
			}
		}
	}
	return out
}

// flatInstallConfig zet het platte formaat (admin_user, gateway, ...) om naar het strikte installConfig
// met wachtwoordverwijzing "secret:admin-password". ok is false als data niet als plat formaat te lezen is.
func flatInstallConfig(data []byte) (installConfig, bool) {
	flat, err := decodeDryRunConfig(data)
	if err != nil {
		return installConfig{}, false
	}
	return installConfig{
		Host:    flat.Host,
		Storage: flat.Storage,
		Bridge:  flat.Bridge,
		IP:      flat.IP,
		DHCP:    flat.DHCP,
		Name:    flat.Name,
		Domain:  flat.Domain,
		Admin:   configAdmin{Username: flat.AdminUser, PasswordRef: "secret:admin-password"},
	}, true
}

// strictConfigArgs geeft args waarin --config naar een tijdelijk strikt bestand (0600, zonder wachtwoord)
// wijst als het bestand plat is. cleanup ruimt het bestand op. changed is false als args ongewijzigd blijven.
func strictConfigArgs(args []string) (newArgs []string, cleanup func(), changed bool) {
	noop := func() {}
	path := configPathFromArgs(args)
	if path == "" || path == "-" {
		return args, noop, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return args, noop, false
	}
	if _, issue := decodeInstallConfig(data); issue == nil {
		return args, noop, false
	}
	cfg, ok := flatInstallConfig(data)
	if !ok {
		return args, noop, false
	}
	dir, err := os.MkdirTemp("", "app-install-")
	if err != nil {
		return args, noop, false
	}
	cleanup = func() { _ = os.RemoveAll(dir) }
	body, _ := json.Marshal(cfg)
	tmp := dir + "/install.json"
	if err := os.WriteFile(tmp, body, 0o600); err != nil {
		cleanup()
		return args, noop, false
	}
	return replaceConfigArg(args, tmp), cleanup, true
}

// realInstallUnavailable is waar bij `install --config X` (zonder --dry-run) het bestand X
// ontbreekt of in geen van beide formaten (strikt of plat) staat. Stdin ("-") wordt niet gelezen.
func realInstallUnavailable(args []string) bool {
	path := configPathFromArgs(args)
	if path == "" || path == "-" {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return true
	}
	if _, issue := decodeInstallConfig(data); issue == nil {
		return false
	}
	_, ok := flatInstallConfig(data)
	return !ok
}
