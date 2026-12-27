// SPDX-License-Identifier: MIT

package redact

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
)

// credentialNames holds the names of the fields that carry a credential, as
// alternatives of a regular expression.
const credentialNames = `password|passphrase|privatekey|clientcertificate|bearertoken|` +
	`idtoken|accesstoken|clientsecret|sharedsecret|apikey|secretkey|` +
	`authorization|credential|basicauthpassword|apnpassword`

// credentialKeys holds the names of the configuration keys and of the variables
// whose value is a credential, as alternatives of a regular expression.
const credentialKeys = `authorizationkey|basicauthpassword|apnpassword|vpnpassword|vpnkey`

// credentialFieldRE matches JSON object keys that are likely to carry
// credentials in OCPP-J payloads and similar structures.
// The pattern is case-insensitive and requires an exact key match.
var credentialFieldRE = regexp.MustCompile(
	`(?i)^(` + credentialNames + `)$`,
)

// credentialKeyRE matches the configuration keys of OCPP 1.6 and the variables of
// OCPP 2.x whose value is a credential. A message names them in one field and has
// the value in another.
var credentialKeyRE = regexp.MustCompile(
	`(?i)^(` + credentialKeys + `)$`,
)

// jwtRE matches strings that look like Base64url-encoded JWT tokens
// (three dot-separated segments starting with "eyJ"). These may appear
// in error messages or description fields.
var jwtRE = regexp.MustCompile(
	`eyJ[A-Za-z0-9\-_]+\.[A-Za-z0-9\-_]+\.[A-Za-z0-9\-_]*`,
)

// Frame scrubs a raw OCPP-J wire frame (a JSON byte slice) by replacing
// the values of credential-bearing fields with [Placeholder] and scrubbing the
// string values as [Text] does. The frame is parsed as JSON, scrubbed
// recursively, and re-serialized. If parsing fails, the frame is scrubbed as free
// text.
func Frame(raw []byte) []byte {
	if !json.Valid(raw) {
		return []byte(Text(string(raw)))
	}

	// Numbers keep their text: a float64 would change the digits of a large one,
	// and would refuse a valid one such as 1e400.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	var value any

	err := decoder.Decode(&value)
	if err != nil {
		return raw
	}

	scrubbed := scrubValue(value)

	// Without the escapes for HTML, which nobody can read. Each report format has
	// its own escapes.
	var out bytes.Buffer

	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)

	err = encoder.Encode(scrubbed)
	if err != nil {
		return raw
	}

	return bytes.TrimSuffix(out.Bytes(), []byte("\n"))
}

// Value returns value, which stands in the JSON field name, as [Frame] scrubs it.
func Value(name string, value any) any {
	return scrubObject(map[string]any{name: value})[name]
}

// scrubValue recursively scrubs JSON values. Objects have credential keys
// replaced; arrays have each element scrubbed; strings are scrubbed
// as free text; other primitives are returned as-is.
func scrubValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return scrubObject(typed)
	case []any:
		return scrubArray(typed)
	case string:
		return Text(typed)
	default:
		return value
	}
}

// scrubObject replaces values for credential-bearing keys and recurses into
// non-credential values.
func scrubObject(obj map[string]any) map[string]any {
	out := make(map[string]any, len(obj))

	for key, val := range obj {
		if credentialFieldRE.MatchString(key) {
			out[key] = Placeholder
		} else {
			out[key] = scrubValue(val)
		}
	}

	if namesCredential(obj) {
		for _, key := range []string{"value", "attributeValue"} {
			if _, present := out[key]; present {
				out[key] = Placeholder
			}
		}

		hideAttributes(out["variableAttribute"])
	}

	// The shared key of a VPN has the name "key", which most objects use for
	// something else.
	if vpn, isObject := out["vpn"].(map[string]any); isObject && vpn["key"] != nil {
		vpn["key"] = Placeholder
	}

	return out
}

// hideAttributes hides the value of each attribute of a reported variable.
func hideAttributes(attributes any) {
	list, isList := attributes.([]any)
	if !isList {
		return
	}

	for _, attribute := range list {
		if object, isObject := attribute.(map[string]any); isObject && object["value"] != nil {
			object["value"] = Placeholder
		}
	}
}

// namesCredential reports whether obj is a configuration key of OCPP 1.6 or a
// variable of OCPP 2.x whose value is a credential.
func namesCredential(obj map[string]any) bool {
	name := obj["key"]

	if variable, isObject := obj["variable"].(map[string]any); isObject {
		name = variable["name"]
	}

	text, isText := name.(string)

	return isText && credentialKeyRE.MatchString(text)
}

// scrubArray recurses into each element of a JSON array.
func scrubArray(arr []any) []any {
	out := make([]any, len(arr))

	for idx, el := range arr {
		out[idx] = scrubValue(el)
	}

	return out
}

// Patterns of the credentials that free text can hold.
var (
	// fieldRE matches a credential field of JSON in a text, with its value. A
	// backslash in the value belongs to the character after it.
	fieldRE = regexp.MustCompile(`(?i)("(?:` + credentialNames + `)"\s*:\s*")(?:[^"\\]|\\.)+`)

	// quotedFieldRE matches such a field when the text quotes the JSON, so
	// that each quote and each backslash has a backslash of its own.
	quotedFieldRE = regexp.MustCompile(
		`(?i)(\\"(?:` + credentialNames + `)\\"\s*:\s*\\")(?:[^"\\]|\\\\(?:\\.|[^\\]))+`)

	// deepFieldRE matches such a field in a text that is quoted more than once.
	deepFieldRE = regexp.MustCompile(`(?i)(\\{2,}"(?:` + credentialNames + `)\\+"\s*:\s*\\+")[^"\\]+`)

	// namedCredentialRE matches the name of a credential in a text, which can have
	// quotes with backslashes. The credential is then in one of the valueREs.
	namedCredentialRE = regexp.MustCompile(`(?i)"(?:` + credentialKeys + `)\\*"`)

	// valueREs match the value of a configuration key or of a variable: without
	// backslashes, quoted once, and quoted more than once.
	valueREs = []*regexp.Regexp{
		regexp.MustCompile(`("(?:value|attributeValue)"\s*:\s*")(?:[^"\\]|\\.)+`),
		regexp.MustCompile(`(\\"(?:value|attributeValue)\\"\s*:\s*\\")(?:[^"\\]|\\\\(?:\\.|[^\\]))+`),
		regexp.MustCompile(`(\\{2,}"(?:value|attributeValue)\\+"\s*:\s*\\+")[^"\\]+`),
	}

	// userInfoRE matches the user and the password of a URL.
	userInfoRE = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://)[^\s/?#"]+@`)

	// authSchemeRE matches the credentials of an Authorization header.
	authSchemeRE = regexp.MustCompile(`(?i)\b(authorization:\s*(?:basic|bearer)|bearer)\s+[a-z0-9._~+/=-]{8,}`)
)

// Text scrubs free text, such as the message of a finding: tokens, the
// credentials of an Authorization header, the user and the password of a URL, and
// the credential fields of JSON that the text quotes. It keeps errors of the
// runner from leaking a credential into a report.
func Text(text string) string {
	text = jwtRE.ReplaceAllString(text, Placeholder)
	text = userInfoRE.ReplaceAllString(text, "${1}"+Placeholder+"@")
	text = authSchemeRE.ReplaceAllString(text, "${1} "+Placeholder)

	fields := []*regexp.Regexp{fieldRE, quotedFieldRE, deepFieldRE}
	if namedCredentialRE.MatchString(text) {
		fields = append(fields, valueREs...)
	}

	for _, field := range fields {
		text = field.ReplaceAllString(text, "${1}"+Placeholder)
	}

	return text
}

// Endpoint returns the scheme and the host of a URL. Its path, its query and its
// user can hold a credential or the name of a customer. The result is empty when
// the text is no such URL.
func Endpoint(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}

	return parsed.Scheme + "://" + parsed.Host
}
