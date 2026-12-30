// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package control_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// contract is the part of docs/control-contract/openapi.yaml that the tests
// compare with the client.
type contract struct {
	Paths      map[string]pathItem `yaml:"paths"`
	Components components          `yaml:"components"`
}

type components struct {
	Schemas map[string]schema `yaml:"schemas"`
}

type pathItem struct {
	Put  *operation `yaml:"put"`
	Post *operation `yaml:"post"`
}

type operation struct {
	Parameters  []parameter    `yaml:"parameters"`
	RequestBody requestBody    `yaml:"requestBody"`
	Responses   map[string]any `yaml:"responses"`
}

type parameter struct {
	Name     string `yaml:"name"`
	In       string `yaml:"in"`
	Required bool   `yaml:"required"`
}

type requestBody struct {
	Content map[string]mediaType `yaml:"content"`
}

type mediaType struct {
	Schema schema `yaml:"schema"`
}

type schema struct {
	Ref        string            `yaml:"$ref"`
	Properties map[string]schema `yaml:"properties"`
	Required   []string          `yaml:"required"`
	OneOf      []schema          `yaml:"oneOf"`
	Enum       []string          `yaml:"enum"`
}

func readContract(t *testing.T) contract {
	t.Helper()

	text, err := os.ReadFile("../../docs/control-contract/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	var parsed contract
	if err := yaml.Unmarshal(text, &parsed); err != nil {
		t.Fatal(err)
	}

	return parsed
}

// operation returns the operation that got the request, and its path.
func (c contract) operation(t *testing.T, got request) (string, *operation) {
	t.Helper()

	for path, item := range c.Paths {
		if !matches(path, got.rawPath) {
			continue
		}

		found := map[string]*operation{http.MethodPut: item.Put, http.MethodPost: item.Post}[got.method]
		if found != nil {
			return path, found
		}
	}

	t.Fatalf("%s %s is not in openapi.yaml", got.method, got.rawPath)

	return "", nil
}

// matches reports whether path has the form of template.
func matches(template, path string) bool {
	want, got := strings.Split(template, "/"), strings.Split(path, "/")

	return slices.EqualFunc(want, got, func(want, got string) bool {
		return want == got || strings.HasPrefix(want, "{")
	})
}

// TestClient_FollowsTheOpenAPIFile sends each request of the client, with each
// member that it can have, and compares it with openapi.yaml.
func TestClient_FollowsTheOpenAPIFile(t *testing.T) {
	t.Parallel()

	object := json.RawMessage(`{"evseId":1}`)
	description := readContract(t)
	seen := map[string]bool{}

	for name, test := range map[string]struct {
		call   func(client *control.Client) error
		status int
	}{
		"register": {func(client *control.Client) error {
			return client.RegisterStation(t.Context(), "CP01", api.StationRegistration{
				OCPPVersion: "2.0.1", SecurityProfile: 3, BasicAuthPassword: "password",
				SerialNumber: "SN1", OrganizationName: "EVCore",
			})
		}, http.StatusNoContent},
		"register for 1.6": {func(client *control.Client) error {
			return client.RegisterStation(t.Context(), "CP01", api.StationRegistration{
				OCPPVersion: "1.6", SecurityProfile: 1, BasicAuthPassword: "6d616465",
			})
		}, http.StatusNoContent},
		"boot": {func(client *control.Client) error {
			return client.SetBootNotificationResponse(t.Context(), "CP01", "Pending", 0)
		}, http.StatusNoContent},
		"id token": {func(client *control.Client) error {
			return client.ProvisionIDToken(t.Context(), "A/B", api.IDToken{
				OCPPVersion: "2.1", Status: "Accepted", Type: "Central", GroupID: "G1", GroupType: "Central",
				Account: json.RawMessage(`{"balance":1}`),
			})
		}, http.StatusNoContent},
		"id token of 2.0.1": {func(client *control.Client) error {
			return client.ProvisionIDToken(t.Context(), "A1", api.IDToken{
				OCPPVersion: "2.0.1", Status: "Accepted", Type: "Central", GroupID: "G1", GroupType: "Central",
			})
		}, http.StatusNoContent},
		"id token of 1.6": {func(client *control.Client) error {
			return client.ProvisionIDToken(t.Context(), "A1", api.IDToken{
				OCPPVersion: "1.6", Status: "Accepted", ParentIDTag: "P1",
			})
		}, http.StatusNoContent},
		"command": {func(client *control.Client) error {
			return client.SendCommand(t.Context(), "CP01", api.Command{
				OCPPVersion: "2.0.1", Action: "Reset", Payload: json.RawMessage(`{}`),
			})
		}, http.StatusAccepted},
		"limit": {func(client *control.Client) error {
			return client.LimitTransaction(t.Context(), "CP01", json.RawMessage(`{"maxCost":5}`))
		}, http.StatusNoContent},
		"profiles": {func(client *control.Client) error {
			return client.ProvideChargingProfiles(t.Context(), "CP01", false)
		}, http.StatusNoContent},
		"pay": {func(client *control.Client) error {
			return client.Pay(t.Context(), "CP01", object)
		}, http.StatusAccepted},
		"scan": {func(client *control.Client) error {
			return client.ScanQRCode(t.Context(), "CP01", object)
		}, http.StatusAccepted},
	} {
		adapter := &fakeAdapter{status: test.status}
		server := httptest.NewServer(adapter)
		t.Cleanup(server.Close)

		client, err := control.New(server.URL, "", nil)
		if err != nil {
			t.Fatal(err)
		}

		if err := test.call(client); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		got := adapter.last(t)
		path, op := description.operation(t, got)
		seen[path] = true

		if _, ok := op.Responses[strconv.Itoa(test.status)]; !ok {
			t.Errorf("%s: openapi.yaml has no answer %d", name, test.status)
		}

		description.checkBody(t, name, op, got.body)
		checkQuery(t, name, op, got.query)
	}

	if len(seen) != len(description.Paths) {
		t.Errorf("the client calls %v, openapi.yaml has %v",
			slices.Sorted(maps.Keys(seen)), slices.Sorted(maps.Keys(description.Paths)))
	}
}

// TestOpenAPIFile_NamesEachErrorStatus checks that a generator finds every error
// answer of ADR 0021 in each operation. Only an operation for a station that
// exists can answer that the station is unknown.
func TestOpenAPIFile_NamesEachErrorStatus(t *testing.T) {
	t.Parallel()

	for path, item := range readContract(t).Paths {
		want := []string{"400", "401", "501", "502", "503"}
		if strings.HasPrefix(path, "/v1/stations/{stationId}/") {
			want = append(want, "404")
		}

		for _, op := range []*operation{item.Put, item.Post} {
			if op == nil {
				continue
			}

			got := slices.DeleteFunc(slices.Sorted(maps.Keys(op.Responses)), func(status string) bool {
				return strings.HasPrefix(status, "2")
			})

			slices.Sort(want)

			if !slices.Equal(got, want) {
				t.Errorf("%s: error answers %v, want %v", path, got, want)
			}
		}
	}
}

// resolve returns the schema that a reference names, or the schema itself.
func (c contract) resolve(of schema) schema {
	if of.Ref == "" {
		return of
	}

	return c.Components.Schemas[strings.TrimPrefix(of.Ref, "#/components/schemas/")]
}

// checkQuery compares the names in the query with the ones of the operation, which
// are all required.
func checkQuery(t *testing.T, name string, op *operation, query url.Values) {
	t.Helper()

	var want []string

	for _, one := range op.Parameters {
		if one.In == "query" && one.Required {
			want = append(want, one.Name)
		}
	}

	if got := slices.Sorted(maps.Keys(query)); !slices.Equal(got, want) {
		t.Errorf("%s: the query has %v, openapi.yaml has %v", name, got, want)
	}
}

// checkBody compares the members of body with the schema of the operation.
func (c contract) checkBody(t *testing.T, name string, op *operation, body string) {
	t.Helper()

	var members map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &members); err != nil {
		t.Fatalf("%s: %v", name, err)
	}

	want := c.resolve(op.RequestBody.Content["application/json"].Schema)

	// The schema of a station and of an id token depends on the OCPP version.
	for _, one := range want.OneOf {
		var version string

		_ = json.Unmarshal(members["ocppVersion"], &version)

		if one = c.resolve(one); slices.Contains(one.Properties["ocppVersion"].Enum, version) {
			want = one
		}
	}

	if want.OneOf != nil {
		t.Fatalf("%s: openapi.yaml has no schema for %s", name, body)
	}

	for member := range members {
		if _, ok := want.Properties[member]; !ok {
			t.Errorf("%s: member %q is not in openapi.yaml", name, member)
		}
	}

	for _, member := range want.Required {
		if _, ok := members[member]; !ok {
			t.Errorf("%s: the required member %q is not sent", name, member)
		}
	}
}
