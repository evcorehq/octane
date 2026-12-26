// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package ocpp16

import (
	"errors"
	"slices"
	"strings"
	"testing"

	ocpp16json "github.com/evcorehq/ocpp16j"

	"github.com/evcorehq/octane/pkg/internal/requirement"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

func Test_brokenMessage(t *testing.T) {
	t.Parallel()

	reason := errors.New("no status")

	for _, test := range []struct {
		action string
		broken func(ocpp16json.Action, error) error
		want   []string
	}{
		{"Authorize", brokenRequest, []string{"OCPP 1.6 section 6.1"}},
		{"BootNotification", brokenConfirmation, []string{"OCPP 1.6 section 6.4"}},
		{"UpdateFirmware", brokenConfirmation, []string{"OCPP 1.6 section 6.56"}},
		{"CertificateSigned", brokenRequest, []string{"Security Whitepaper section 5.1"}},
		{"SignedUpdateFirmware", brokenConfirmation, []string{"Security Whitepaper section 5.22"}},
		{"Unknown", brokenRequest, nil},
	} {
		err := test.broken(ocpp16json.Action(test.action), reason)
		if got := api.BrokenRequirements(err); !slices.Equal(got, test.want) || !errors.Is(err, reason) {
			t.Errorf("%s: %q, %v; want %q", test.action, got, err, test.want)
		}
	}
}

func Test_brokenMessage_isKnown(t *testing.T) {
	t.Parallel()

	for _, action := range strings.Fields(coreMessages + " " + securityMessages) {
		for _, offset := range []int{0, 1} {
			broken := api.BrokenRequirements(
				brokenMessage(ocpp16json.Action(action), offset, errors.New("wrong")),
			)
			if len(broken) != 1 || !requirement.Known(api.OCPP16, broken[0]) {
				t.Errorf("%s: unknown requirement %q", action, broken)
			}
		}
	}
}
