package bundle

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// MakeBundle bouwt een tar met manifest.json (eerst) en daarna de bestanden.
func MakeBundle(files []PackFile) ([]byte, error) {
	m := Manifest{Versie: BundleVersion}
	for _, f := range files {
		sum := sha256.Sum256(f.Data)
		m.Bestanden = append(m.Bestanden, Entry{Soort: f.Soort, Pad: f.Pad, SHA256: hex.EncodeToString(sum[:]), Grootte: int64(len(f.Data))})
	}
	mdata, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	all := append([]PackFile{{Pad: ManifestName, Data: mdata}}, files...)
	for _, f := range all {
		hdr := &tar.Header{Name: f.Pad, Mode: 0o644, Size: int64(len(f.Data)), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ParseManifest leest manifest.json. Ongeldige JSON, onbekende velden of extra tekst na het object
// geven een fout met "manifest" in de tekst. Valideert NIET (dat doet ValidateManifest).
func ParseManifest(data []byte) (Manifest, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("manifest: ongeldige JSON: %w", err)
	}

	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		return Manifest{}, fmt.Errorf("manifest: extra tekst na het JSON-object")
	}

	return m, nil
}

// ValidateManifest controleert het manifest en geeft de eerste fout in gewone taal (Nederlands):
//   - Versie moet BundleVersion zijn;
//   - minstens één bestand van elk soort KindTemplate, KindCore en KindDBM; ander soort is een fout;
//   - Pad is niet leeg, relatief, zonder ".." en zonder backslash, niet gelijk aan ManifestName, en uniek;
//   - SHA256 is precies 64 kleine hexadecimale tekens;
//   - Grootte >= 0.
//
// De foutmelding noemt het pad of soort waar het misgaat.
func ValidateManifest(m Manifest) error {
	if m.Versie != BundleVersion {
		return fmt.Errorf("versie %d wordt niet ondersteund (verwacht %d)", m.Versie, BundleVersion)
	}

	aanwezig := map[string]bool{}
	gezien := map[string]bool{}

	for _, e := range m.Bestanden {
		switch e.Soort {
		case KindTemplate, KindCore, KindDBM:
			aanwezig[e.Soort] = true
		default:
			return fmt.Errorf("onbekend soort %q bij pad %q", e.Soort, e.Pad)
		}

		if e.Pad == "" {
			return fmt.Errorf("leeg pad bij soort %q", e.Soort)
		}
		if e.Pad == ManifestName {
			return fmt.Errorf("pad %q is gereserveerd voor het manifest", e.Pad)
		}
		if strings.HasPrefix(e.Pad, "/") {
			return fmt.Errorf("pad %q is absoluut, het moet relatief zijn", e.Pad)
		}
		if strings.Contains(e.Pad, "\\") {
			return fmt.Errorf("pad %q bevat een backslash", e.Pad)
		}
		for _, deel := range strings.Split(e.Pad, "/") {
			if deel == ".." {
				return fmt.Errorf("pad %q bevat \"..\"", e.Pad)
			}
		}
		if gezien[e.Pad] {
			return fmt.Errorf("pad %q komt meerdere keren voor", e.Pad)
		}
		gezien[e.Pad] = true

		if len(e.SHA256) != 64 {
			return fmt.Errorf("sha256 bij pad %q moet 64 tekens lang zijn", e.Pad)
		}
		for _, c := range e.SHA256 {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				return fmt.Errorf("sha256 bij pad %q bevat een ongeldig teken %q (alleen kleine hexadecimale tekens)", e.Pad, c)
			}
		}

		if e.Grootte < 0 {
			return fmt.Errorf("grootte bij pad %q is negatief", e.Pad)
		}
	}

	for _, soort := range []string{KindTemplate, KindCore, KindDBM} {
		if !aanwezig[soort] {
			return fmt.Errorf("soort %q ontbreekt in het manifest", soort)
		}
	}

	return nil
}

// ScanTar leest de tar één keer. Geeft de inhoud van manifest.json (max MaxManifestBytes) en per
// gewoon bestand (tar.TypeReg, behalve het manifest) de sha256 (kleine hex) en grootte, op naam
// zonder voorloop "./". Een leesfout midden in de tar (afgekapt, ongeldige header) geeft een fout
// die ErrCorrupt omwikkelt (errors.Is); geen manifest geeft ErrNoManifest. Een lege of
// niet-tar-invoer is ErrCorrupt of ErrNoManifest. Hasht via io.Copy, leest niets in het geheugen.
func ScanTar(r io.Reader) (manifest []byte, sums map[string]FileSum, err error) {
	tr := tar.NewReader(r)
	sums = make(map[string]FileSum)
	found := false
	headers := 0
	for {
		hdr, nerr := tr.Next()
		if nerr == io.EOF {
			break
		}
		if nerr != nil {
			if headers == 0 {
				// Geen geldige tar-header gelezen: behandel als niet-tar-invoer.
				return nil, nil, fmt.Errorf("%w: %v", ErrNoManifest, nerr)
			}
			return nil, nil, fmt.Errorf("%w: %v", ErrCorrupt, nerr)
		}
		headers++
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		name := strings.TrimPrefix(hdr.Name, "./")
		if name == ManifestName {
			data, rerr := io.ReadAll(io.LimitReader(tr, MaxManifestBytes+1))
			if rerr != nil {
				return nil, nil, fmt.Errorf("%w: %v", ErrCorrupt, rerr)
			}
			if len(data) > MaxManifestBytes {
				return nil, nil, fmt.Errorf("manifest.json is groter dan %d bytes", MaxManifestBytes)
			}
			manifest = data
			found = true
			continue
		}
		h := sha256.New()
		n, cerr := io.Copy(h, tr)
		if cerr != nil {
			return nil, nil, fmt.Errorf("%w: %v", ErrCorrupt, cerr)
		}
		sums[name] = FileSum{SHA256: hex.EncodeToString(h.Sum(nil)), Grootte: n}
	}
	if !found {
		return nil, nil, ErrNoManifest
	}
	return manifest, sums, nil
}

// CompareEntries vergelijkt het manifest met de gemeten sommen en geeft per manifestregel (in
// manifestvolgorde) een EntryResult. OK=false met Reden "ontbreekt in de bundel",
// "controlesom komt niet overeen" of "grootte komt niet overeen" (in die voorrang).
func CompareEntries(m Manifest, sums map[string]FileSum) []EntryResult {
	res := make([]EntryResult, 0, len(m.Bestanden))
	for _, e := range m.Bestanden {
		r := EntryResult{Soort: e.Soort, Pad: e.Pad, OK: true}
		s, ok := sums[e.Pad]
		switch {
		case !ok:
			r.OK = false
			r.Reden = "ontbreekt in de bundel"
		case s.SHA256 != e.SHA256:
			r.OK = false
			r.Reden = "controlesom komt niet overeen"
		case s.Grootte != e.Grootte:
			r.OK = false
			r.Reden = "grootte komt niet overeen"
		}
		res = append(res, r)
	}
	return res
}

// VerifyBundle voert alles uit: ScanTar, ParseManifest, ValidateManifest, CompareEntries.
// Een fout in een van de eerste drie geeft Report{OK:false, Fout:<tekst>} (zonder Items, Versie 0
// tenzij het manifest gelezen is). Anders OK = alle items OK. Geeft nooit een Go-fout of panic.
func VerifyBundle(r io.Reader) (rep Report) {
	defer func() {
		if p := recover(); p != nil {
			rep = Report{OK: false, Fout: "interne fout bij controle van de bundel"}
		}
	}()

	data, err := io.ReadAll(r)
	if err != nil {
		return Report{OK: false, Fout: ErrCorrupt.Error()}
	}
	if err := checkTarComplete(data); err != nil {
		return Report{OK: false, Fout: err.Error()}
	}

	raw, sums, err := ScanTar(bytes.NewReader(data))
	if err != nil {
		return Report{OK: false, Fout: err.Error()}
	}
	m, err := ParseManifest(raw)
	if err != nil {
		return Report{OK: false, Fout: err.Error()}
	}
	if err := ValidateManifest(m); err != nil {
		return Report{OK: false, Versie: m.Versie, Fout: err.Error()}
	}
	items := CompareEntries(m, sums)
	ok := true
	for _, it := range items {
		if !it.OK {
			ok = false
			break
		}
	}
	return Report{OK: ok, Versie: m.Versie, Items: items}
}

// checkTarComplete controleert of de tar tot en met het einde leesbaar is,
// inclusief het eindmarkering-blok (twee nulblokken van 512 bytes).
func checkTarComplete(data []byte) error {
	if len(data) < 1024 || len(data)%512 != 0 {
		return ErrCorrupt
	}
	for _, b := range data[len(data)-1024:] {
		if b != 0 {
			return ErrCorrupt
		}
	}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		_, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return ErrCorrupt
		}
		if _, err := io.Copy(io.Discard, tr); err != nil {
			return ErrCorrupt
		}
	}
}
