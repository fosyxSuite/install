package cli

import "strings"

// Buiten een Proxmox-shell: vraag of het een bestaande Proxmox-host is en geef instructies. Pure logica.

// OutsideProxmoxPrompt is de eerste vraag buiten een Proxmox-shell (exacte tekst).
const OutsideProxmoxPrompt = "Installeren op een bestaande Proxmox-host? (yes/no)"

// OutsideAnswerHint is de melding bij een antwoord dat yes noch no is.
const OutsideAnswerHint = "Antwoord yes of no"

// OutsideHostPlaceholder staat in de instructies waar de gebruiker zijn host invult.
const OutsideHostPlaceholder = "<proxmox-host>"

// OutsideInstallerURL is waar het installscript te downloaden is.
const OutsideInstallerURL = "https://install.fosyx.com/fosyx-installer"

// OutsideCopyLines geeft de drie exacte regels om te kopiëren: download, chmod +x, start.
func OutsideCopyLines() []string {
	return []string{
		"curl -fsSL -o fosyx-installer " + OutsideInstallerURL,
		"chmod +x fosyx-installer",
		"./fosyx-installer",
	}
}

// OutsideWebSteps geeft de genummerde stappen voor de webinterface.
func OutsideWebSteps() []string {
	return []string{
		"1. Open de webinterface in je browser: https://" + OutsideHostPlaceholder + ":8006 en log in als root.",
		"2. Klik in de linkerboom op Datacenter en daarna op je node (de Proxmox-server).",
		"3. Klik bovenaan rechts op Shell om een terminal in de browser te openen.",
		"4. Plak de drie regels onder 'Kopieer deze regels' in de Shell, één voor één, en druk na elke regel op Enter.",
	}
}

// OutsideSSHSteps geeft de genummerde stappen voor SSH.
func OutsideSSHSteps() []string {
	return []string{
		"1. Open een terminal op je eigen computer en voer uit: ssh root@" + OutsideHostPlaceholder,
		"2. Plak de drie regels onder 'Kopieer deze regels' in de SSH-sessie, één voor één.",
	}
}

// FormatOutsideInstructions bouwt de tekst voor yes. Bevat nooit wachtwoorden.
func FormatOutsideInstructions() string {
	var b strings.Builder
	b.WriteString("Installeren op een bestaande Proxmox-host:\n\n")
	b.WriteString("Via de webinterface:\n")
	for _, s := range OutsideWebSteps() {
		b.WriteString(s + "\n")
	}
	b.WriteString("\nVia SSH:\n")
	for _, s := range OutsideSSHSteps() {
		b.WriteString(s + "\n")
	}
	b.WriteString("\nKopieer deze regels:\n")
	for _, c := range OutsideCopyLines() {
		b.WriteString(c + "\n")
	}
	return b.String()
}

// OutsideInstructionsDoc geeft het JSON-document voor --json.
func OutsideInstructionsDoc() map[string]any {
	return map[string]any{
		"status": "instructions",
		"stappen": map[string]any{
			"webinterface": OutsideWebSteps(),
			"ssh":          OutsideSSHSteps(),
		},
		"regels": OutsideCopyLines(),
	}
}

// OutsideAnswer zet een antwoord om met ParseYesNo: (yes, ok). Leeg of onbekend → ok false.
func OutsideAnswer(line string) (yes bool, ok bool) {
	return ParseYesNo(strings.TrimSpace(line))
}
