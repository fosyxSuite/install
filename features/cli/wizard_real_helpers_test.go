package cli

import (
	"bufio"
	"strings"
)

// newReader maakt een invoerlezer voor wizardtests.
func newReader(s string) *bufio.Reader { return bufio.NewReader(strings.NewReader(s)) }

// testOutput maakt een output die alleen stdout vult (stderr wordt genegeerd).
func testOutput(sb *strings.Builder) output {
	return output{stdout: sb, stderr: &strings.Builder{}, msg: messages{}, redact: nil}
}
