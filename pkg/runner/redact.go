// SPDX-License-Identifier: MIT

package runner

import (
	"regexp"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// hiddenPassword replaces a password in a trace or a finding.
const hiddenPassword = "***"

// redactor hides the station passwords of a run (ADR 0027, constitution
// principle X). The zero value hides nothing.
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
	if r.passwords == nil {
		return append([]byte(nil), data...)
	}

	return r.passwords.ReplaceAll(data, []byte(hiddenPassword))
}
