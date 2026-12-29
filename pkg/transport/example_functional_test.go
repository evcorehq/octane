// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package transport_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/transport"
)

// Connect a station to a CSMS and exchange one message. The CSMS of this
// example sends each message back.
func ExampleDial() {
	csms := httptest.NewServer(http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			conn, err := websocket.Accept(writer, request,
				&websocket.AcceptOptions{Subprotocols: []string{"ocpp1.6"}})
			if err != nil {
				return
			}

			kind, text, err := conn.Read(request.Context())
			if err == nil {
				_ = conn.Write(request.Context(), kind, text)
			}

			_, _, _ = conn.Read(request.Context()) // until the station closes
		},
	))
	defer csms.Close()

	ctx := context.Background()
	address := "ws" + strings.TrimPrefix(csms.URL, "http") + "/CP01"

	station, err := transport.Dial(ctx, address, transport.DialOptions{
		Subprotocols: []string{"ocpp1.6"},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() { _ = station.Close() }()

	err = station.SendText(ctx, []byte(`["any JSON array"]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	answer, err := station.ExpectText(ctx)
	fmt.Println(string(answer), err)
	fmt.Println(station.IsOpen())
	// Output:
	// ["any JSON array"] <nil>
	// true
}
