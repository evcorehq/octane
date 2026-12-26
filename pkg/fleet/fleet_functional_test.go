// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package fleet_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/evcorehq/virtual-evse/vevseapi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/evcorehq/octane/pkg/fleet"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

const csmsURL = "ws://host.docker.internal:9210/"

// server is a hand-written fleet server. It runs one fleet at a time.
type server struct {
	vevseapi.UnimplementedFleetServiceServer

	plan *vevseapi.StartFleetRequest
}

func (s *server) StartFleet(
	_ context.Context, plan *vevseapi.StartFleetRequest,
) (*vevseapi.StartFleetResponse, error) {
	if s.plan != nil {
		return nil, status.Error(codes.AlreadyExists, "a fleet runs")
	}

	s.plan = plan

	return &vevseapi.StartFleetResponse{}, nil
}

func (s *server) GetFleet(context.Context, *vevseapi.GetFleetRequest) (*vevseapi.GetFleetResponse, error) {
	if s.plan == nil {
		return nil, status.Error(codes.NotFound, "no fleet")
	}

	return &vevseapi.GetFleetResponse{Fleet: testFleet()}, nil
}

func (s *server) StopFleet(context.Context, *vevseapi.StopFleetRequest) (*vevseapi.StopFleetResponse, error) {
	if s.plan == nil {
		return nil, status.Error(codes.NotFound, "no fleet")
	}

	s.plan = nil

	return &vevseapi.StopFleetResponse{Fleet: testFleet()}, nil
}

func testFleet() *vevseapi.Fleet {
	return &vevseapi.Fleet{
		Stations: []*vevseapi.FleetStation{
			{StationId: "fleet001", State: "charging", Completed: 2, Failed: 1},
			{StationId: "fleet002", State: "stopped", Completed: 1, Error: "the machine is busy"},
			{StationId: "fleet003", State: "failed", Error: "no boot"},
		},
		Answers: []*vevseapi.FleetAnswers{
			{Action: "Authorize", Count: 9},
			{Action: "StartTransaction", Count: 6, Refused: 1},
		},
	}
}

// serve returns a client of a new server.
func serve(t *testing.T) (*fleet.Client, *server) {
	t.Helper()

	var config net.ListenConfig

	listener, err := config.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	backend := &server{}
	grpcServer := grpc.NewServer()
	vevseapi.RegisterFleetServiceServer(grpcServer, backend)

	go func() { _ = grpcServer.Serve(listener) }()

	t.Cleanup(grpcServer.Stop)

	client, err := fleet.New(listener.Addr().String(), csmsURL)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = client.Close() })

	return client, backend
}

func TestClient(t *testing.T) {
	t.Parallel()

	client, backend := serve(t)

	if err := client.StartFleet(t.Context(), 3); err != nil {
		t.Fatal(err)
	}

	profile := backend.plan.GetProfile()
	if backend.plan.GetCount() != 3 || backend.plan.GetSessions() != 0 ||
		profile.GetCsmsUrl() != csmsURL || profile.GetOcppVersion() != "1.6" {
		t.Errorf("plan %v", backend.plan)
	}

	want := api.FleetStatus{
		Transactions: 5, Completed: 3, Failed: 1, Down: 2, Reason: "fleet002: the machine is busy",
	}

	if got, err := client.FleetStatus(t.Context()); err != nil || got != want {
		t.Errorf("status %+v, %v; want %+v", got, err, want)
	}

	if err := client.StartFleet(t.Context(), 1); status.Code(err) != codes.AlreadyExists {
		t.Errorf("second fleet: %v", err)
	}

	if got, err := client.StopFleet(t.Context()); err != nil || got != want {
		t.Errorf("last status %+v, %v", got, err)
	}

	if _, err := client.StopFleet(t.Context()); status.Code(err) != codes.NotFound {
		t.Errorf("second stop: %v", err)
	}

	if _, err := client.FleetStatus(t.Context()); status.Code(err) != codes.NotFound {
		t.Errorf("status without a fleet: %v", err)
	}
}

func TestStartFleet_count(t *testing.T) {
	t.Parallel()

	client, backend := serve(t)

	for _, count := range []int{-1, 0, 101} {
		if err := client.StartFleet(t.Context(), count); err == nil {
			t.Errorf("%d stations: no error", count)
		}
	}

	if backend.plan != nil {
		t.Errorf("the server got %v", backend.plan)
	}
}

func TestNew_invalid(t *testing.T) {
	t.Parallel()

	for _, test := range [][2]string{{"", csmsURL}, {"localhost:50051", ""}, {"\x00", csmsURL}} {
		if _, err := fleet.New(test[0], test[1]); !errors.Is(err, fleet.ErrInvalidEndpoint) {
			t.Errorf("New(%q, %q): %v", test[0], test[1], err)
		}
	}
}
