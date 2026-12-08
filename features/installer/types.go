package installer

import (
	"context"
	"time"
)

// Stapnamen van de standaardinstallatie.
const (
	StepCreateContainer = "create-container"
	StepStartContainer  = "start-container"
	StepDatabase        = "database"
	StepCore            = "core"
)

// Statuswaarden in StepResult.Status.
const (
	StatusDone           = "done"            // gelukt, niet teruggedraaid
	StatusAlreadyDone    = "already_done"    // eerder gelukt en nog in orde: overgeslagen
	StatusFailed         = "failed"          // mislukt (en niets om op te ruimen)
	StatusSkipped        = "skipped"         // nooit gestart omdat een eerdere stap faalde of de run werd onderbroken
	StatusRolledBack     = "rolled_back"     // teruggedraaid
	StatusRollbackFailed = "rollback_failed" // Undo gaf een fout
)

// Created legt vast wat een stap zelf aanmaakte.
type Created struct {
	VMID int  `json:"vmid,omitempty"`
	Made bool `json:"made"` // true = de installer maakte iets aan dat Undo moet opruimen
}

// Step is één installatiestap met zijn ongedaanmaak-actie.
type Step struct {
	Name string
	Run  func(ctx context.Context) (Created, error)
	Undo func(ctx context.Context, c Created) error
	// Check is de stap-controle: true = het resultaat van deze stap is op de host
	// nog in orde. nil = er is geen controle mogelijk (dan telt alleen het Prior).
	Check func(ctx context.Context) (bool, error)
}

// Record is een voltooide (of mislukte maar opruimbare) stap met wat hij maakte.
type Record struct {
	Step    Step
	Created Created
}

// Prior is wat een eerdere run over één stap vastlegde (wordt bewaard in de database).
type Prior struct {
	Name     string    `json:"name"`
	Done     bool      `json:"done"`     // de stap slaagde en is niet teruggedraaid
	Created  Created   `json:"created"`  // wat de installer voor deze stap maakte
	Started  time.Time `json:"started"`  // start van de laatste poging; zero = onbekend (Options.Now was nil)
	Finished time.Time `json:"finished"` // einde van de laatste poging; zero = onbekend of nog bezig
	Running  bool      `json:"running"`  // alleen true in de kopie die OnStart krijgt
}

// Options stuurt Resume.
type Options struct {
	Prior []Prior // uitkomsten van de vorige run, op stapnaam
	// OnStep (mag nil) krijgt na elke stap een KOPIE van alle priors (zodat de
	// toestand ook bij een harde onderbreking bewaard is).
	OnStep func(priors []Prior)
	// OnStart (mag nil) krijgt vlak VOOR het uitvoeren van een stap (niet bij een
	// overgeslagen stap) een KOPIE van alle priors; die stap heeft dan Running = true
	// en Started gezet.
	OnStart func(priors []Prior)
	// Now (mag nil) levert de klok voor Started/Finished. Nil = tijden blijven zero.
	Now func() time.Time
}

// StepResult is de uitkomst per stap.
type StepResult struct {
	Name          string `json:"name"`
	Status        string `json:"status"`
	Error         string `json:"error,omitempty"`          // fout van Run
	RollbackError string `json:"rollback_error,omitempty"` // fout van Undo
}

// RunResult is de uitkomst van Execute of Resume. Steps heeft één item per stap,
// in uitvoervolgorde.
type RunResult struct {
	Steps       []StepResult `json:"steps"`
	FailedStep  string       `json:"failed_step,omitempty"`
	RolledBack  bool         `json:"rolled_back"`
	Interrupted bool         `json:"interrupted,omitempty"` // onderbroken (bv. Ctrl-C), vervolgbaar
	Err         error        `json:"-"`                     // eerste fout, nil bij succes
}
