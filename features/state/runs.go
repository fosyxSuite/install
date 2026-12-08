package state

import (
	"context"
	"encoding/json"
	"fmt"
)

// All geeft alle bewaarde installaties (state <> ”) op volgorde van id, met hun stappen.
func (r *Repository) All(ctx context.Context) ([]InstallRun, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, host, vmid, adapter, config, state FROM installaties WHERE state <> '' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("installaties lezen: %w", err)
	}
	var runs []InstallRun
	for rows.Next() {
		var run InstallRun
		if err := rows.Scan(&run.ID, &run.Host, &run.VMID, &run.Adapter, &run.Config, &run.State); err != nil {
			rows.Close()
			return nil, fmt.Errorf("installatie lezen: %w", err)
		}
		runs = append(runs, run)
	}
	rerr := rows.Err()
	rows.Close()
	if rerr != nil {
		return nil, fmt.Errorf("installaties lezen: %w", rerr)
	}
	for i := range runs {
		steps, err := r.loadSteps(ctx, runs[i].ID)
		if err != nil {
			return nil, err
		}
		runs[i].Steps = steps
	}
	return runs, nil
}

// StatusJSONRuns geeft {"installaties":[{"id":N,"stappen":[{naam,status,status_tekst,started,finished}]}]}.
// Zonder installaties precies {"installaties":[]}; er is geen top-level aantal.
func StatusJSONRuns(runs []InstallRun) string {
	type stap struct {
		Naam        string `json:"naam"`
		Status      string `json:"status"`
		StatusTekst string `json:"status_tekst"`
		Started     string `json:"started"`
		Finished    string `json:"finished"`
	}
	type inst struct {
		ID      int64  `json:"id"`
		Stappen []stap `json:"stappen"`
	}
	out := struct {
		Installaties []inst `json:"installaties"`
	}{Installaties: []inst{}}
	for _, run := range runs {
		in := inst{ID: run.ID, Stappen: []stap{}}
		for _, s := range run.Steps {
			code := StepStatus(s)
			in.Stappen = append(in.Stappen, stap{s.Name, code, StepStatusText(code), FormatTS(s.Started), FormatTS(s.Finished)})
		}
		out.Installaties = append(out.Installaties, in)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return `{"installaties":[]}`
	}
	return string(b)
}
