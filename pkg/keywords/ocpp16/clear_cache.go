// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// csmsSendsClearCache implements:
//
//	the CSMS sends ClearCache to station {station:string} within {timeout:duration}
//
// It waits for a ClearCache CALL, reads it as ClearCache.req (OCPP 1.6
// section 6.11, a message with no fields, so any field fails the step), and
// stashes the uniqueID for the subsequent response keyword.
func csmsSendsClearCache(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	station := args.String("station")
	timeout := args.Duration("timeout")

	_, err := receiveCSMSRequest[clearcache.Req](ctx, state, station, ocpp16json.ActionClearCache, timeout)

	return err
}

// stationRespondsToClearCache implements:
//
//	station {station:string} responds to ClearCache with status {status:string}
//
// It sends a ClearCache.conf (OCPP 1.6 section 6.12) with the given status
// for the pending ClearCache CALL. A status that is not a ClearCacheStatus
// (section 7.20) fails the step before anything is sent.
func stationRespondsToClearCache(
	ctx context.Context,
	state api.State,
	args api.Args,
) error {
	return answerWithStatus(
		ctx, state, args, ocpp16json.ActionClearCache,
		func(status string) (clearcache.Conf, error) {
			return clearcache.NewConf(clearcache.ConfFields{Status: ocpp16types.ClearCacheStatus(status)})
		},
	)
}
