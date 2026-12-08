package cli

import (
	"strings"

	"fosyxinstaller/features/installer"
)

// containerSummary geeft de samenvattingsregel (met "\n") over de container-stappen:
// beide stappen done → "container aangemaakt en gestart"; beide already_done →
// "container bestaat al, overgeslagen"; anders (of zonder die stappen) "".
func containerSummary(res installer.RunResult, msg messages) string {
	create, start := "", ""
	for _, s := range res.Steps {
		switch s.Name {
		case installer.StepCreateContainer:
			create = s.Status
		case installer.StepStartContainer:
			start = s.Status
		}
	}
	english := strings.HasPrefix(msg["installDone"], "Fosyx Core is installed")
	switch {
	case create == installer.StatusDone && start == installer.StatusDone:
		if english {
			return "container created and started\n"
		}
		return "container aangemaakt en gestart\n"
	case create == installer.StatusAlreadyDone && start == installer.StatusAlreadyDone:
		if english {
			return "container already exists, skipped\n"
		}
		return "container bestaat al, overgeslagen\n"
	}
	return ""
}
