package bundle

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
)

// ReadArtifacts controleert de bundel (zoals VerifyBundle, op bytes) en geeft per soort
// (KindTemplate, KindCore, KindDBM) de inhoud van het bestand uit de tar. Is de bundel
// beschadigd of onvolledig (Report.OK is onwaar, of een soort ontbreekt): fout die het
// rapport-Fout of de ontbrekende soort noemt. Doet geen netwerk- of schijfaanroepen.
func ReadArtifacts(data []byte) (map[string][]byte, error) {
	if err := checkTarComplete(data); err != nil {
		return nil, err
	}

	rep := VerifyBundle(bytes.NewReader(data))
	if !rep.OK {
		if rep.Fout != "" {
			return nil, errors.New(rep.Fout)
		}
		for _, it := range rep.Items {
			if !it.OK {
				return nil, fmt.Errorf("bundel onvolledig: %s (%s): %s", it.Soort, it.Pad, it.Reden)
			}
		}
		return nil, ErrCorrupt
	}

	tr := tar.NewReader(bytes.NewReader(data))
	files := map[string][]byte{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, ErrCorrupt
		}
		if !h.FileInfo().Mode().IsRegular() {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, ErrCorrupt
		}
		files[h.Name] = b
	}

	manifestData, ok := files[ManifestName]
	if !ok {
		return nil, ErrNoManifest
	}
	m, err := ParseManifest(manifestData)
	if err != nil {
		return nil, err
	}

	out := make(map[string][]byte, 3)
	for _, kind := range []string{KindTemplate, KindCore, KindDBM} {
		found := false
		for _, e := range m.Bestanden {
			if e.Soort != kind {
				continue
			}
			b, ok := files[e.Pad]
			if !ok {
				return nil, fmt.Errorf("artefact %q ontbreekt in de tar", e.Pad)
			}
			out[kind] = b
			found = true
			break
		}
		if !found {
			return nil, fmt.Errorf("soort %q ontbreekt in de bundel", kind)
		}
	}
	return out, nil
}
