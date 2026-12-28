// SPDX-License-Identifier: MIT

package runner

import (
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"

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
	// passwords matches the secrets of the run.
	passwords *regexp.Regexp
}

// newRedactor returns a redactor for the passwords and the token of security. A
// password that is text is also hidden in the hexadecimal form of OCPP 1.6, and a
// token as a URL has it (ADR 0045). The
// letter case does not count, because it means nothing in hexadecimal digits.
func newRedactor(security api.Security) redactor {
	var secrets []string

	if password := security.StationPassword; password != "" {
		secrets = append(secrets, password, hex.EncodeToString([]byte(password)), security.NextPassword())
	}

	if token := security.StationToken; token != "" {
		secrets = append(secrets, token, url.PathEscape(token), url.QueryEscape(token))
	}

	if len(secrets) == 0 {
		return redactor{passwords: nil}
	}

	for index, secret := range secrets {
		secrets[index] = regexp.QuoteMeta(secret)
	}

	return redactor{passwords: regexp.MustCompile("(?i)" + strings.Join(secrets, "|"))}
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
