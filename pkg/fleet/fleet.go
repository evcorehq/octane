// SPDX-License-Identifier: MIT

package fleet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/evcorehq/virtual-evse/vevseapi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// ErrInvalidEndpoint is returned by [New] for an endpoint that is no host and
// port, or without the URL of the CSMS.
var ErrInvalidEndpoint = errors.New("fleet: invalid endpoint")

// The plan of every fleet. The names follow the rules of virtual-evse: the
// first station is fleet001, with the id token EC000001.
const (
	stationPrefix = "fleet"
	stationFormat = "%s%03d"
	idTokenFormat = "EC%06X"

	// script makes a station charge for a minute at the speed of the plan.
	script = `plug-in
wait 10s
token
wait-for ChargingStarted 60s
wait 10m
unplug
wait 10s
`
	speed         = 10
	ramp          = 5 * time.Second // for each station, shortened by speed
	meterInterval = 10 * time.Second
	oneEVSE       = 1
	currentA      = 32
	phases        = 3
)

// The API of the server names what it counts.
const (
	startTransaction = "StartTransaction"
	stateFailed      = "failed"
	stateStopped     = "stopped"
)

// Client implements [api.FleetServer] with the gRPC API of vevse serve. It
// is safe for concurrent use.
type Client struct {
	conn    *grpc.ClientConn
	service vevseapi.FleetServiceClient
	csmsURL string
}

var _ api.FleetServer = (*Client)(nil)

// New returns a client for the server at endpoint, such as "localhost:50051".
// The stations connect to csmsURL, the base WebSocket URL of the CSMS as the
// stations see it. New does not connect yet. The connection has no TLS, so
// the server must be on this machine or in a network that you trust.
func New(endpoint, csmsURL string) (*Client, error) {
	if endpoint == "" || csmsURL == "" {
		return nil, fmt.Errorf("%w: it needs the server and the URL of the CSMS", ErrInvalidEndpoint)
	}

	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidEndpoint, err)
	}

	return &Client{conn: conn, service: vevseapi.NewFleetServiceClient(conn), csmsURL: csmsURL}, nil
}

// Close closes the connection. It does not stop the fleet.
func (c *Client) Close() error {
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("fleet: close: %w", err)
	}

	return nil
}

// Identities implements [api.FleetServer].
func (*Client) Identities(count int) []api.FleetIdentity {
	identities := make([]api.FleetIdentity, max(count, 0))

	for index := range identities {
		identities[index] = api.FleetIdentity{
			StationID: fmt.Sprintf(stationFormat, stationPrefix, index+1),
			IDToken:   fmt.Sprintf(idTokenFormat, index+1),
		}
	}

	return identities
}

// StartFleet implements [api.FleetServer]. It returns once the server has
// taken the plan.
func (c *Client) StartFleet(ctx context.Context, count int) error {
	const maxCount = 100 // the limit of the server
	if count < 1 || count > maxCount {
		return fmt.Errorf("fleet: %d stations: %w", count, errCount)
	}

	_, err := c.service.StartFleet(ctx, &vevseapi.StartFleetRequest{
		Profile: &vevseapi.Profile{
			OcppVersion: api.OCPP16.String(), StationId: stationPrefix, CsmsUrl: c.csmsURL,
			Evses: oneEVSE, ConnectorType: "cType2", MaxCurrentA: currentA,
			Vendor: "evcore", Model: "virtual-evse", FirmwareVersion: "1.0",
			MeterInterval: durationpb.New(meterInterval),
		},
		Demand: &vevseapi.Demand{CurrentA: currentA, Phases: phases},
		Count:  int32(count),
		Script: script,
		Speed:  speed,
		Ramp:   durationpb.New(time.Duration(count) * ramp),
	})
	if err != nil {
		return fmt.Errorf("fleet: start %d stations: %w", count, err)
	}

	return nil
}

var errCount = errors.New("a fleet has 1 to 100 stations")

// FleetStatus implements [api.FleetServer].
func (c *Client) FleetStatus(ctx context.Context) (api.FleetStatus, error) {
	answer, err := c.service.GetFleet(ctx, &vevseapi.GetFleetRequest{})
	if err != nil {
		return api.FleetStatus{}, fmt.Errorf("fleet: status: %w", err)
	}

	return statusOf(answer.GetFleet()), nil
}

// StopFleet implements [api.FleetServer].
func (c *Client) StopFleet(ctx context.Context) (api.FleetStatus, error) {
	answer, err := c.service.StopFleet(ctx, &vevseapi.StopFleetRequest{})
	if err != nil {
		return api.FleetStatus{}, fmt.Errorf("fleet: stop: %w", err)
	}

	return statusOf(answer.GetFleet()), nil
}

func statusOf(now *vevseapi.Fleet) api.FleetStatus {
	var status api.FleetStatus

	for _, station := range now.GetStations() {
		status.Completed += int(station.GetCompleted())
		status.Failed += int(station.GetFailed())

		if station.GetState() == stateFailed || station.GetState() == stateStopped {
			status.Down++

			if status.Reason == "" {
				status.Reason = station.GetStationId() + ": " + station.GetError()
			}
		}
	}

	for _, answers := range now.GetAnswers() {
		if answers.GetAction() == startTransaction {
			status.Transactions = int(answers.GetCount() - answers.GetRefused())
		}
	}

	return status
}
