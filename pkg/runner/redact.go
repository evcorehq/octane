// SPDX-License-Identifier: MIT

package runner

import (
	"regexp"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// hiddenPassword replaces a password in a trace or a finding.
const hiddenPassword = "***"

// Patterns of a frame that carries a password in the configuration key
// AuthorizationKey (Security Whitepaper section 2.3). A person who runs the
// operator steps by hand may choose any password.
var (
	passwordFrame = regexp.MustCompile(`(?i)"AuthorizationKey"`)
	frameValue    = regexp.MustCompile(`"value"\s*:\s*"(?:[^"\\]|\\.)*"`)
)

// redactor hides the station passwords of a run (ADR 0027, constitution
// principle X). The zero value hides only the value of AuthorizationKey.
type redactor struct {
	passwords *regexp.Regexp
}

// newRedactor returns a redactor for the passwords of security. The
// passwords are hexadecimal digits, so their letter case does not count.
func newRedactor(security api.Security) redactor {
	if security.StationPassword == "" {
		return redactor{passwords: nil}
	}

	return redactor{passwords: regexp.MustCompile(
		"(?i)" + regexp.QuoteMeta(security.StationPassword) + "|" + regexp.QuoteMeta(security.NextPassword()),
	)}
}

// text returns a copy of data with every password hidden.
func (r redactor) text(data []byte) []byte {
	data = append([]byte(nil), data...)

	if passwordFrame.Match(data) {
		data = frameValue.ReplaceAll(data, []byte(`"value":"`+hiddenPassword+`"`))
	}

	if r.passwords == nil {
		return data
	}

	return r.passwords.ReplaceAll(data, []byte(hiddenPassword))
}
