// SPDX-License-Identifier: MIT

package lifecycle

import (
	"errors"
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// maxClockDifference is how far the clock of the CSMS may be from the one of
// OCTANE. OCPP gives no limit, so it is wide: a computer that sets its clock over
// the network is right to the second.
const maxClockDifference = 5 * time.Minute

var errNotNow = errors.New("the CSMS did not give its current time")

// CheckCurrentTime checks that got, which the CSMS gave as its current time, is
// near the time of the clock of the story. A station sets its clock with it.
func CheckCurrentTime(state api.State, got time.Time) error {
	if now := state.Now(); now.Sub(got).Abs() > maxClockDifference {
		return fmt.Errorf(
			"%w: %s is more than %s from %s",
			errNotNow, got.UTC().Format(time.RFC3339), maxClockDifference, now.UTC().Format(time.RFC3339),
		)
	}

	return nil
}
