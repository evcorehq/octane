// SPDX-License-Identifier: MIT

package ocpp16

import (
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// maxMsgIDAction is the number of characters of the action in a message id.
// It leaves room for the prefix and a counter of four digits.
const maxMsgIDAction = 24

// nextMsgID generates the next unique message identifier for a CALL
// originating from station for action. It uses a per-station counter
// stored in the stash so that IDs are deterministic and unique within
// a scenario — no math/rand or time.Now are used (constitution principle IV).
//
// The generated ID has the form "octane-{action}-{n}" where n begins
// at 1 and increments with each call for the same station. A long action is
// cut, because a message id has at most 36 characters (OCPP-J 1.6 section
// 4.1.4); n alone keeps the id unique.
func nextMsgID(state api.State, station, action string) string {
	key := msgCounterKey(station)
	n := 1

	value, _ := state.Pop(key)
	if last, ok := value.(int); ok {
		n += last
	}

	state.Stash(key, n)

	name := strings.ToLower(action[:min(len(action), maxMsgIDAction)])

	return fmt.Sprintf("octane-%s-%d", name, n)
}
