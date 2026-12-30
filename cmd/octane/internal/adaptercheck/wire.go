// SPDX-License-Identifier: MIT

package adaptercheck

import (
	"context"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/transport"
)

const (
	subprotocol = "ocpp1.6"
	bootID      = "octane-check-boot"
	bootAction  = "BootNotification"
	command     = "ClearCache"

	// wireTimeout is the time for the whole check of a command.
	wireTimeout = 30 * time.Second
)

var (
	errBoot    = errors.New("the CSMS did not accept the BootNotification")
	errAbsent  = errors.New("the command did not arrive")
	errConnect = errors.New("connect the station")
)

// RunCommand connects the station of the check to the CSMS at endpoint, asks
// the adapter for ClearCache, and checks that it arrives on the wire. A CSMS
// may send other requests to a new station, such as its own configuration: the
// station answers them with NotImplemented. The station signs in with the default
// profile of security (ADR 0048). RunCommand returns an error when the station
// cannot connect, because the adapter is not to blame for that.
func RunCommand(
	ctx context.Context,
	endpoint string,
	security api.Security,
	adapter api.Controller,
) (Result, error) {
	result := Result{Name: "A command arrives at the station (OCPP 1.6)", Status: Works}

	ctx, cancel := context.WithTimeout(ctx, wireTimeout)
	defer cancel()

	err := commandArrives(ctx, endpoint, security, adapter)

	switch {
	case errors.Is(err, errConnect):
		return Result{}, err
	case errors.Is(err, api.ErrNotSupported):
		result.Status, result.Detail = NotSupported, hidePassword(err.Error(), security.StationPassword)
	case err != nil:
		result.Status, result.Detail = Breaks, hidePassword(err.Error(), security.StationPassword)
	default:
	}

	return result, nil
}

// hidePassword hides the password in text, also in the hexadecimal form of OCPP
// 1.6: an adapter can repeat the request in its error (constitution principle X).
func hidePassword(text, password string) string {
	if password == "" {
		return text
	}

	forms := regexp.QuoteMeta(password) + "|" + hex.EncodeToString([]byte(password))

	return regexp.MustCompile("(?i)"+forms).ReplaceAllLiteralString(text, "***")
}

func commandArrives(ctx context.Context, endpoint string, security api.Security, adapter api.Controller) error {
	registration, err := security.Registration(api.OCPP16, security.DefaultProfile)
	if err != nil {
		return fmt.Errorf("register the station: %w", err)
	}

	if registration.BasicAuthPassword != "" {
		// The CSMS can make the password itself (ADR 0047).
		registration.UsePassword = func(made string) { registration.BasicAuthPassword = made }
	}

	if err := adapter.RegisterStation(ctx, Station, registration); err != nil {
		return fmt.Errorf("register the station: %w", err)
	}

	conn, err := connect(ctx, endpoint, security, registration)
	if err != nil {
		return err
	}

	defer func() { _ = conn.Close() }()

	if err := boot(ctx, conn); err != nil {
		return err
	}

	asked := make(chan error, 1)

	// The adapter may answer only after the station has answered the command.
	go func() {
		asked <- adapter.SendCommand(ctx, Station, api.Command{
			OCPPVersion: api.OCPP16.String(), Action: command, Payload: json.RawMessage("{}"),
		})
	}()

	arrived := make(chan error, 1)

	go func() { arrived <- awaitCommand(ctx, conn) }()

	return outcome(asked, arrived)
}

// connect connects the station with the credentials of its registration.
func connect(
	ctx context.Context,
	endpoint string,
	security api.Security,
	registration api.StationRegistration,
) (transport.Station, error) {
	base, err := security.Endpoint(security.DefaultProfile, endpoint)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errConnect, err)
	}

	address, err := url.JoinPath(base, Station)
	if err != nil {
		return nil, fmt.Errorf("%w: wrong address of the CSMS", errConnect)
	}

	config := &tls.Config{RootCAs: security.RootCAs, MinVersion: tls.VersionTLS12}
	options := transport.DialOptions{Subprotocols: []string{subprotocol}, TLSConfig: config}

	if registration.SerialNumber != "" {
		// The station sends it also when the CSMS does not name its CA.
		config.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return security.StationCertificate, nil
		}
	}

	if registration.BasicAuthPassword != "" {
		password, err := hex.DecodeString(registration.BasicAuthPassword)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errConnect, api.ErrInvalidPassword)
		}

		options.BasicAuth = &transport.BasicAuth{Username: Station, Password: password}
	}

	conn, err := transport.Dial(ctx, address, options)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errConnect, err)
	}

	return conn, nil
}

// outcome waits for the answer of the adapter and for the command. A refusal
// of the adapter says more than a command that did not arrive.
func outcome(asked, arrived <-chan error) error {
	var errArrived error

	select {
	case err := <-asked:
		if err != nil {
			return fmt.Errorf("ask for the command: %w", err)
		}

		return <-arrived
	case errArrived = <-arrived:
	}

	if err := <-asked; err != nil {
		return fmt.Errorf("ask for the command: %w", err)
	}

	return errArrived
}

// boot sends a BootNotification, and waits until the CSMS accepts it.
func boot(ctx context.Context, conn transport.Station) error {
	name, err := ocpp16types.NewCiString20Type("OCTANE")
	if err != nil {
		return fmt.Errorf("BootNotification: %w", err)
	}

	payload, errPayload := ocpp16json.EncodePayload(bootnotification.NewReq(bootnotification.ReqFields{
		ChargeBoxSerialNumber:   nil,
		ChargePointModel:        name,
		ChargePointSerialNumber: nil,
		ChargePointVendor:       name,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterSerialNumber:       nil,
		MeterType:               nil,
	}))
	id, errID := ocpp16json.NewUniqueId(bootID)
	call, errCall := ocpp16json.NewCall(id, bootAction, payload)

	if err := errors.Join(errPayload, errID, errCall, send(ctx, conn, call)); err != nil {
		return fmt.Errorf("BootNotification: %w", err)
	}

	answer, err := await(ctx, conn, func(message ocpp16json.Message) bool {
		return message.MessageType() != ocpp16json.MessageTypeCall && message.UniqueId() == id
	})
	if err != nil {
		return fmt.Errorf("%w: %w", errBoot, err)
	}

	result, isResult := answer.(ocpp16json.CallResult)
	if !isResult {
		return errBoot
	}

	conf, err := ocpp16json.DecodePayload[bootnotification.Conf](result.Payload())
	if err != nil {
		return fmt.Errorf("%w: %w", errBoot, err)
	}

	if conf.Status() != ocpp16types.RegistrationStatusAccepted {
		return fmt.Errorf("%w: status %s", errBoot, conf.Status())
	}

	return nil
}

// awaitCommand waits for the command, and accepts it.
func awaitCommand(ctx context.Context, conn transport.Station) error {
	call, err := await(ctx, conn, func(message ocpp16json.Message) bool {
		call, isCall := message.(ocpp16json.Call)

		return isCall && call.Action() == command
	})
	if err != nil {
		return fmt.Errorf("%w: %w", errAbsent, err)
	}

	conf, errConf := clearcache.NewConf(clearcache.ConfFields{Status: ocpp16types.ClearCacheStatusAccepted})
	payload, errPayload := ocpp16json.EncodePayload(conf)
	answer, errAnswer := ocpp16json.NewCallResult(call.UniqueId(), payload)

	if err := errors.Join(errConf, errPayload, errAnswer, send(ctx, conn, answer)); err != nil {
		return fmt.Errorf("answer the command: %w", err)
	}

	return nil
}

// await reads messages until wanted is true for one, and returns it. It
// answers every other request with NotImplemented.
func await(
	ctx context.Context,
	conn transport.Station,
	wanted func(ocpp16json.Message) bool,
) (ocpp16json.Message, error) {
	for {
		text, err := conn.ExpectText(ctx)
		if err != nil {
			return nil, fmt.Errorf("read: %w", err)
		}

		message, err := ocpp16json.Parse(text)
		if err != nil {
			return nil, fmt.Errorf("read: %w", err)
		}

		if wanted(message) {
			return message, nil
		}

		if message.MessageType() != ocpp16json.MessageTypeCall {
			continue
		}

		refusal, err := ocpp16json.NewCallError(
			message.UniqueId(), ocpp16json.ErrorCodeNotImplemented, "", json.RawMessage("{}"))
		if err := errors.Join(err, send(ctx, conn, refusal)); err != nil {
			return nil, err
		}
	}
}

func send(ctx context.Context, conn transport.Station, message ocpp16json.Message) error {
	text, err := message.MarshalJSON()
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}

	if err := conn.SendText(ctx, text); err != nil {
		return fmt.Errorf("send: %w", err)
	}

	return nil
}
