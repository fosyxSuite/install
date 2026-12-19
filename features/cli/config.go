package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func runConfig(cmd command, args []string, stdin io.Reader, asJSON bool, out output) int {
	flags, path, values := configFlags(cmd.name)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return out.text(commandHelp(cmd, out.msg))
		}
		return out.failure(exitUsage, out.msg["configFlagError"]+"\n"+commandHelp(cmd, out.msg))
	}
	cfg, code, ok := loadInstallConfig(cmd, flags, *path, values, stdin, out, false)
	if !ok {
		return code
	}
	return writeConfigResult(cmd.name, cfg, asJSON, out)
}

// loadInstallConfig leest, samenvoegt en valideert de configuratie na het parsen van de vlaggen.
// ok=false betekent dat de fout al op stderr staat en code de exitcode is.
// Met auto (nepadapter bij `install`) zijn storage, bridge en name niet verplicht
// (de installer kiest ze zelf) en geldt DHCP als het IP-veld leeg is.
func loadInstallConfig(cmd command, flags *flag.FlagSet, path string, values *installConfig, stdin io.Reader, out output, auto bool) (installConfig, int, bool) {
	if flags.NArg() != 0 || path == "" {
		return installConfig{}, out.failure(exitUsage, out.msg["configFlagError"]+"\n"+commandHelp(cmd, out.msg)), false
	}
	data, err := readConfigSource(path, stdin)
	if err != nil {
		return installConfig{}, out.failure(exitFailure, out.msg["configReadError"]), false
	}
	file, issue := decodeInstallConfig(data)
	if issue != nil {
		return installConfig{}, configUsageError(issue, out), false
	}
	explicit := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	cfg := mergeInstallConfig(file, *values, explicit)
	if auto && strings.TrimSpace(cfg.IP) == "" {
		cfg.DHCP = true
	}
	issue = validateInstallConfig(cfg)
	if auto {
		issue = validateAutoConfig(cfg)
	}
	if issue != nil {
		return installConfig{}, configUsageError(issue, out), false
	}
	return cfg, exitOK, true
}

func configFlags(name string) (*flag.FlagSet, *string, *installConfig) {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	path := flags.String("config", "", "")
	values := new(installConfig)
	flags.StringVar(&values.Host, "host", "", "")
	flags.StringVar(&values.Storage, "storage", "", "")
	flags.StringVar(&values.Bridge, "bridge", "", "")
	flags.StringVar(&values.IP, "ip", "", "")
	flags.BoolVar(&values.DHCP, "dhcp", false, "")
	flags.StringVar(&values.Name, "name", "", "")
	flags.StringVar(&values.Domain, "domain", "", "")
	flags.StringVar(&values.Admin.Username, "admin", "", "")
	flags.StringVar(&values.Admin.PasswordRef, "admin-password-ref", "", "")
	return flags, path, values
}

func readConfigSource(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}

func configUsageError(issue *configIssue, out output) int {
	message := out.msg[issue.key]
	if issue.field != "" {
		message = fmt.Sprintf(message, issue.field)
	}
	return out.failure(exitUsage, message+"\n"+out.msg["configExample"]+"\n"+configExample)
}

func writeConfigResult(commandName string, cfg installConfig, asJSON bool, out output) int {
	if commandName == "config validate" {
		if asJSON {
			return out.json(struct {
				Valid bool `json:"valid"`
			}{Valid: true})
		}
		return out.text(out.msg["configValid"] + "\n")
	}
	cfg = redactInstallConfig(cfg, out.redact.Redact)
	if asJSON {
		return out.json(cfg)
	}
	return out.text(formatInstallConfig(cfg, out.msg))
}

func redactInstallConfig(cfg installConfig, redact func(string) string) installConfig {
	cfg.Host = redact(cfg.Host)
	cfg.Storage = redact(cfg.Storage)
	cfg.Bridge = redact(cfg.Bridge)
	cfg.IP = redact(cfg.IP)
	cfg.Name = redact(cfg.Name)
	cfg.Domain = redact(cfg.Domain)
	cfg.Admin.Username = redact(cfg.Admin.Username)
	cfg.Admin.PasswordRef = redact(cfg.Admin.PasswordRef)
	return cfg
}
