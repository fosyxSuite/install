package platform

import (
	"io"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// RedactMask is de tekst die een geheim vervangt.
const RedactMask = "***"

// RedactText vervangt alle voorkomens van bekende geheimen door RedactMask.
// Lege geheimen worden overgeslagen en langere geheimen krijgen voorrang.
func RedactText(text string, secrets []string) string {
	// Sorteer een kopie zodat de volgorde van de invoer behouden blijft.
	sorted := append([]string(nil), secrets...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return len(sorted[i]) > len(sorted[j])
	})
	for _, secret := range sorted {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, RedactMask)
		}
	}
	return text
}

var (
	inlineSecret = regexp.MustCompile(`(?i)\b(?:(token=|password=|passwd=|secret=|api_key=|apikey=)[^\s\v\p{Z}\x{0085}&"']+|(authorization:[\t ]+bearer[\t ]+)[^\s\v\p{Z}\x{0085}]+)`)
	pemMarker    = regexp.MustCompile(`-----(BEGIN|END) ((?:[A-Z0-9]+ )*PRIVATE KEY)-----`)
)

type privateKeyBlock struct {
	start int
	end   int // Nul betekent dat het blok nog open is.
}

// Herken dezelfde PEM-blokken bij maskering en bij het bepalen van de buffergrens.
func privateKeyBlocks(text string) []privateKeyBlock {
	var blocks []privateKeyBlock
	var label string
	for _, match := range pemMarker.FindAllStringSubmatchIndex(text, -1) {
		kind := text[match[2]:match[3]]
		keyLabel := text[match[4]:match[5]]
		if label == "" && kind == "BEGIN" {
			blocks = append(blocks, privateKeyBlock{start: match[0]})
			label = keyLabel
		} else if kind == "END" && keyLabel == label {
			blocks[len(blocks)-1].end = match[1]
			label = ""
		}
	}
	return blocks
}

// MaskPatterns maskeert waarden achter bekende sleutelnamen en Bearer-headers.
// De sleutelnaam en scheidingstekens blijven behouden. Een PEM-blok wordt
// geheel gemaskeerd, bij een ontbrekende afsluiting tot het einde van de tekst.
func MaskPatterns(text string) string {
	// Gebruik dezelfde patroonherkenning als Redactor.Redact.
	return maskPatterns(text, func(plain string) string { return plain })
}

// Verwerk PEM-blokken als geheel voordat losse waarden worden gemaskeerd.
func maskPatterns(text string, redactPlain func(string) string) string {
	var out strings.Builder
	offset := 0
	for _, block := range privateKeyBlocks(text) {
		writeMaskedText(&out, text[offset:block.start], redactPlain)
		out.WriteString(RedactMask)
		if block.end == 0 {
			return out.String()
		}
		offset = block.end
	}
	writeMaskedText(&out, text[offset:], redactPlain)
	return out.String()
}

// Herken de oorspronkelijke sleutel voordat bekende geheimen in de omringende tekst worden vervangen.
func writeMaskedText(out *strings.Builder, text string, redactPlain func(string) string) {
	offset := 0
	for _, match := range inlineSecret.FindAllStringSubmatchIndex(text, -1) {
		valueStart := match[3]
		if valueStart < 0 {
			valueStart = match[5]
		}
		out.WriteString(redactPlain(text[offset:match[0]]))
		out.WriteString(text[match[0]:valueStart])
		out.WriteString(RedactMask)
		offset = match[1]
	}
	out.WriteString(redactPlain(text[offset:]))
}

// safePrefix geeft het aantal bytes dat een RedactWriter al veilig mag doorgeven.
func safePrefix(buf string) int {
	// Houd het PEM-blok vast tot de regel met de bijbehorende eindmarkering volledig is.
	end := strings.LastIndexByte(buf, '\n') + 1
	if end == 0 {
		return 0
	}
	for _, block := range privateKeyBlocks(buf) {
		if block.start >= end {
			break
		}
		if block.end == 0 || block.end > end {
			return strings.LastIndexByte(buf[:block.start], '\n') + 1
		}
	}
	return end
}

// Redactor houdt de bekende geheime waarden bij en past ze toe op tekst.
type Redactor struct {
	mu      sync.RWMutex
	secrets []string
}

// NewRedactor maakt een Redactor met de opgegeven geheimen.
func NewRedactor(secrets ...string) *Redactor {
	r := &Redactor{}
	r.Add(secrets...)
	return r
}

// Add registreert extra geheimen (lege waarden en dubbelen worden genegeerd).
func (r *Redactor) Add(secrets ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range secrets {
		if s == "" || r.has(s) {
			continue
		}
		r.secrets = append(r.secrets, s)
	}
}

func (r *Redactor) has(s string) bool {
	for _, x := range r.secrets {
		if x == s {
			return true
		}
	}
	return false
}

// Secrets geeft een kopie van de bekende geheimen.
func (r *Redactor) Secrets() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.secrets...)
}

// Redact maskeert herkenbare geheime waarden en bekende geheimen in de overige tekst.
func (r *Redactor) Redact(text string) string {
	// Herken bijvoorbeeld password= ook wanneer de letter a als geheim is geregistreerd.
	secrets := r.Secrets()
	return maskPatterns(text, func(plain string) string {
		return RedactText(plain, secrets)
	})
}

// RedactWriter is een io.Writer die alles redacted doorgeeft aan w.
// Hij bufferd tot een regeleinde (of tot een geopend PEM-blok is afgesloten),
// zodat een geheim dat over twee Write-aanroepen verdeeld is toch wordt herkend.
type RedactWriter struct {
	mu  sync.Mutex
	w   io.Writer
	r   *Redactor
	buf string
}

// NewRedactWriter omhult w (bv. os.Stdout, os.Stderr of het logboek).
func NewRedactWriter(w io.Writer, r *Redactor) *RedactWriter {
	return &RedactWriter{w: w, r: r}
}

// Write bufferd p en geeft alle volledige regels redacted door.
// Bij succes is n altijd len(p).
func (rw *RedactWriter) Write(p []byte) (int, error) {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	rw.buf += string(p)
	k := safePrefix(rw.buf)
	if k == 0 {
		return len(p), nil
	}
	out := rw.r.Redact(rw.buf[:k])
	rw.buf = rw.buf[k:]
	if _, err := io.WriteString(rw.w, out); err != nil {
		return len(p), err
	}
	return len(p), nil
}

// Flush geeft de rest van de buffer redacted door.
func (rw *RedactWriter) Flush() error {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	if rw.buf == "" {
		return nil
	}
	out := rw.r.Redact(rw.buf)
	rw.buf = ""
	_, err := io.WriteString(rw.w, out)
	return err
}

// Close doet Flush; de onderliggende writer wordt niet gesloten.
func (rw *RedactWriter) Close() error { return rw.Flush() }
