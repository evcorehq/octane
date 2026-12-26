// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package runner

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// FuzzRedactor checks that a frame stays valid JSON after its passwords are
// hidden: one invalid frame would make the whole report invalid. It also checks
// that no password that the CSMS chose stays.
func FuzzRedactor(f *testing.F) {
	for _, seed := range []string{"0f0f", "", `a"b`, `\`, `"`, "\n", "é\xff", `","key":"x`} {
		f.Add(seed)
	}

	security := api.Security{StationPassword: "00112233445566778899aabbccddeeff"}

	f.Fuzz(func(t *testing.T, password string) {
		encoded, err := json.Marshal(password)
		if err != nil {
			t.Fatalf("encode %q: %v", password, err)
		}

		frame := bytes.Join([][]byte{
			[]byte(`[2,"1","ChangeConfiguration",{"key":"AuthorizationKey","value": `), encoded, []byte(`}]`),
		}, nil)

		want := `[2,"1","ChangeConfiguration",{"key":"AuthorizationKey","value":"***"}]`
		if got := newRedactor(security).text(frame); string(got) != want {
			t.Fatalf("text(%s) = %s, want %s", frame, got, want)
		}
	})
}
