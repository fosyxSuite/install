package cli

import "maps"

// secretCommands zijn de commando's voor geheimen en hosts.
func secretCommands() []command {
	cmds := append([]command{
		{
			name: "secret set",
			examples: []string{
				"app secret set demo - < token.txt",
				"app secret set demo --file token.txt",
				"app secret set demo --env DEMO_TOKEN",
			},
		},
		{name: "secret list", examples: []string{"app secret list", "app secret list --json"}},
	}, hostCommands()...)
	cmds = append(cmds, preflightCommands()...)
	cmds = append(cmds, systemCommands()...)
	cmds = append(cmds, logsCommands()...)
	return append(cmds, trustCommands()...)
}

// trustCommands zijn de commando's voor het vertrouwen van SSH-hostsleutels.
func trustCommands() []command {
	return []command{{
		name: "host trust",
		examples: []string{
			"app host trust pve1",
			"app host trust pve1 --address 10.0.0.5",
			"app host trust pve1 --hostkey-fingerprint SHA256:abc... < /dev/null",
		},
	}}
}

// secretMessages geeft de teksten van de geheimen- en host-commando's in de gekozen taal.
func secretMessages(lang string) messages {
	msg := secretOnlyMessages(lang)
	maps.Copy(msg, hostMessages(lang))
	maps.Copy(msg, preflightMessages(lang))
	maps.Copy(msg, systemMessages(lang))
	maps.Copy(msg, logsMessages(lang))
	maps.Copy(msg, trustMessages(lang))
	maps.Copy(msg, dryRunMessages(lang))
	return msg
}
