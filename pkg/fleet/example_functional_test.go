// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package fleet_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/fleet"
)

// The CSMS must know these stations and id tokens before the fleet starts.
func ExampleClient_Identities() {
	client, err := fleet.New("localhost:50051", "ws://host.docker.internal:9210/")
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, identity := range client.Identities(2) {
		fmt.Println(identity.StationID, identity.IDToken)
	}

	fmt.Println(client.Close())
	// Output:
	// fleet001 EC000001
	// fleet002 EC000002
	// <nil>
}
