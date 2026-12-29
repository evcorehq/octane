// SPDX-License-Identifier: MIT

// Package redact removes credentials from OCPP messages and from free text,
// before they reach a report.
//
// It looks for the names of the fields that hold a credential, such as password
// and idToken, for the configuration keys that do, such as AuthorizationKey, for
// the user and the password of a URL, and for Authorization headers. Each
// credential becomes [Placeholder].
package redact

// Placeholder is the string that replaces any redacted value.
const Placeholder = "<redacted>"
