// SPDX-License-Identifier: MIT

package runner

import (
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// hiddenPassword replaces a password in a trace or a finding.
const hiddenPassword = "***"

// Patterns of a frame that carries a password in the configuration key
// AuthorizationKey (Security Whitepaper section 2.3) or in the variable
// BasicAuthPassword (OCPP 2.0.1 part 2, use case A01). A person who runs the
// operator steps by hand may choose any password, and so may the CSMS.
var (
	passwordFrame = regexp.MustCompile(`(?i)"(?:AuthorizationKey|BasicAuthPassword)"`)
	frameValue    = regexp.MustCompile(`"(value|attributeValue)"\s*:\s*"(?:[^"\\]|\\.)*"`)
)

// redactor hides the station passwords of a run (ADR 0027, constitution
// principle X). The zero value hides only the values of these frames.
type redactor struct {
	passwords *regexp.Regexp
}

// newRedactor returns a redactor for the passwords of security. A password that is
// text is also hidden in the hexadecimal form of OCPP 1.6 (ADR 0048). The letter case
// does not count, because it means nothing in hexadecimal digits.
func newRedactor(security api.Security) redactor {
	if security.StationPassword == "" {
		return redactor{passwords: nil}
	}

	return redactor{passwords: regexp.MustCompile("(?i)" + strings.Join([]string{
		regexp.QuoteMeta(security.StationPassword),
		hex.EncodeToString([]byte(security.StationPassword)),
		regexp.QuoteMeta(security.NextPassword()),
	}, "|"))}
}

// text returns a copy of data with every password hidden.
func (r redactor) text(data []byte) []byte {
	data = append([]byte(nil), data...)

	if passwordFrame.Match(data) {
		data = frameValue.ReplaceAll(data, []byte(`"$1":"`+hiddenPassword+`"`))
	}

	if r.passwords == nil {
		return data
	}

	return r.passwords.ReplaceAll(data, []byte(hiddenPassword))
}
