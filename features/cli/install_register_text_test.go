package cli

import (
	"testing"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
)

func TestAlreadyDoneRegisterStepSaysSkippedButOtherStepsKeepGenericText(t *testing.T) {
	msg := messages{
		"stepStatus.already_done":   "overgeslagen (al klaar)",
		"stepSkipped.register-host": "overgeslagen",
	}
	reg := installer.StepResult{Name: installer.StepRegisterHost, Status: installer.StatusAlreadyDone}
	if got := stepStatusText(reg, msg); got != "overgeslagen" {
		t.Errorf("register-host: %q", got)
	}
	core := installer.StepResult{Name: installer.StepCore, Status: installer.StatusAlreadyDone}
	if got := stepStatusText(core, msg); got != "overgeslagen (al klaar)" {
		t.Errorf("core: %q", got)
	}
}

func TestFailedRegistrationNeverRollsBack(t *testing.T) {
	sc := adapters.Scenario{}
	tests := []struct {
		failed string
		auto   bool
		want   bool
	}{
		{installer.StepRegisterHost, true, false},
		{installer.StepRegisterHost, false, false},
		{installer.StepCore, false, true},
		{installer.StepDatabase, true, true},
		{installer.StepDatabase, false, false},
	}
	for _, tc := range tests {
		if got := rollbackWanted(sc, tc.failed, tc.auto); got != tc.want {
			t.Errorf("%s auto=%v: %v", tc.failed, tc.auto, got)
		}
	}
	sc.RollbackOnFailure = true
	if rollbackWanted(sc, installer.StepRegisterHost, true) || !rollbackWanted(sc, installer.StepDatabase, false) {
		t.Error("RollbackOnFailure: registratie nooit, andere stappen wel")
	}
}
