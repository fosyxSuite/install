package installer

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStepResultJSONHasStapAndUitkomst(t *testing.T) {
	cases := map[string]string{
		StatusDone: "aangemaakt", StatusAlreadyDone: "overgeslagen", StatusFailed: "mislukt",
		StatusSkipped: "overgeslagen", StatusRolledBack: "aangemaakt", StatusRollbackFailed: "mislukt",
	}
	for status, want := range cases {
		data, err := json.Marshal(StepResult{Name: StepCreateContainer, Status: status})
		if err != nil {
			t.Fatal(err)
		}
		s := string(data)
		if !strings.Contains(s, `"stap":"create-container"`) || !strings.Contains(s, `"uitkomst":"`+want+`"`) ||
			!strings.Contains(s, `"name":"create-container"`) || !strings.Contains(s, `"status":"`+status+`"`) {
			t.Errorf("%s: %s", status, s)
		}
	}
}
