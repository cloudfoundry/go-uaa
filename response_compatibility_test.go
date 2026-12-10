package uaa_test

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	uaa "github.com/cloudfoundry-community/go-uaa"
	"golang.org/x/oauth2"
)

type zoneResponseTransport struct {
	body string
}

func (transport *zoneResponseTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	body := transport.body
	if request.URL.Path == "/identity-zones" {
		body = "[" + body + "]"
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}, nil
}

func TestIdentityZoneSessionLimitResponse(t *testing.T) {
	for _, tc := range []struct {
		name       string
		wireValue  string
		wantValues []string
	}{
		{"legacy true", "true", []string{"true", "1"}},
		{"legacy false", "false", []string{"false", "-1", ""}},
		{"unlimited", "-1", []string{"-1"}},
		{"single session", "1", []string{"1"}},
		{"multiple sessions", "4", []string{"4"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := &zoneResponseTransport{body: `{"id":"example","config":{"tokenPolicy":{"refreshTokenUnique":` + tc.wireValue + `}}}`}
			api, err := uaa.New("https://uaa.example.test", uaa.WithToken(&oauth2.Token{AccessToken: "test"}), uaa.WithClient(&http.Client{Transport: transport}))
			if err != nil {
				t.Fatal(err)
			}
			assertPolicy := func(t *testing.T, zone uaa.IdentityZone) {
				t.Helper()
				body, err := json.Marshal(zone.Config.TokenPolicy)
				if err != nil {
					t.Fatal(err)
				}
				var policy map[string]json.RawMessage
				if err := json.Unmarshal(body, &policy); err != nil {
					t.Fatal(err)
				}
				got := string(policy["refreshTokenUnique"])
				if !slices.Contains(tc.wantValues, got) {
					t.Errorf("refreshTokenUnique = %q after round trip, want one of %q", got, tc.wantValues)
				}
			}
			t.Run("get", func(t *testing.T) {
				zone, err := api.GetIdentityZone("example")
				if err != nil {
					t.Fatal(err)
				}
				assertPolicy(t, *zone)
			})
			t.Run("list", func(t *testing.T) {
				zones, err := api.ListIdentityZones()
				if err != nil {
					t.Fatal(err)
				}
				if len(zones) != 1 {
					t.Fatalf("got %d zones, want 1", len(zones))
				}
				assertPolicy(t, zones[0])
			})
		})
	}
}
