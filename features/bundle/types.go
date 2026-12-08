package bundle

import "errors"

// ManifestName is de bestandsnaam van het manifest in de tar.
const ManifestName = "manifest.json"

// BundleVersion is de enige ondersteunde bundelindeling.
const BundleVersion = 1

// Soorten artefacten die een bundel moet bevatten.
const (
	KindTemplate = "template"
	KindCore     = "core"
	KindDBM      = "dbm"
)

// MaxManifestBytes is de maximale grootte van manifest.json.
const MaxManifestBytes = 1 << 20

var (
	// ErrNoManifest: de tar bevat geen manifest.json.
	ErrNoManifest = errors.New("manifest.json ontbreekt in de bundel")
	// ErrCorrupt: de tar is niet te lezen (beschadigd of afgekapt).
	ErrCorrupt = errors.New("bundel is beschadigd of geen geldige tar")
)

// Entry beschrijft één artefact in het manifest.
type Entry struct {
	Soort   string `json:"soort"`
	Pad     string `json:"pad"`
	SHA256  string `json:"sha256"`
	Grootte int64  `json:"grootte"`
}

// Manifest is de inhoud van manifest.json.
type Manifest struct {
	Versie    int     `json:"versie"`
	Bestanden []Entry `json:"bestanden"`
}

// FileSum is de gemeten som en grootte van een bestand in de tar.
type FileSum struct {
	SHA256  string
	Grootte int64
}

// EntryResult is de uitkomst van de controle van één manifestregel.
type EntryResult struct {
	Soort string `json:"soort"`
	Pad   string `json:"pad"`
	OK    bool   `json:"ok"`
	Reden string `json:"reden,omitempty"`
}

// Report is de uitkomst van VerifyBundle. OK is alleen waar zonder Fout en met alle items ok.
type Report struct {
	OK     bool          `json:"ok"`
	Versie int           `json:"versie"`
	Items  []EntryResult `json:"items"`
	Fout   string        `json:"fout,omitempty"`
}

// PackFile is een bestand dat MakeBundle in de tar zet.
type PackFile struct {
	Soort string
	Pad   string
	Data  []byte
}
