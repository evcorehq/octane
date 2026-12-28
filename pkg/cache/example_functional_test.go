// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package cache_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/evcorehq/octane/pkg/cache"
)

// Keep the result of a story, and read it again. Any change of an input gives
// another key, so the old result is not found.
func Example() {
	dir, err := os.MkdirTemp("", "octane-cache")
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() { _ = os.RemoveAll(dir) }()

	results, err := cache.Open(dir)
	if err != nil {
		fmt.Println(err)

		return
	}

	ctx := context.Background()
	key := cache.Key{
		TestID:          "chargepoint_boot_accepted",
		ScopeKey:        "CP01",
		CSMSEndpointSHA: "the digest of the endpoint",
		OctaneVersion:   "v0.4.0",
		OCPPVersion:     "1.6",
		StoryContentSHA: "the digest of the story",
		ParameterSHA:    "",
	}

	err = results.Put(ctx, key, cache.Entry{
		Result:    []byte(`{"status":"passed"}`),
		Trace:     nil,
		WrittenAt: time.Now(),
		TTL:       time.Hour,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	entry, err := results.Get(ctx, key)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(entry.Result))

	key.OctaneVersion = "v0.5.0"
	_, err = results.Get(ctx, key)
	fmt.Println(errors.Is(err, cache.ErrCacheMiss))
	// Output:
	// {"status":"passed"}
	// true
}
