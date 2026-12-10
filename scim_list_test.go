package uaa_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	uaa "github.com/cloudfoundry-community/go-uaa"
	"golang.org/x/oauth2"
)

type projectedUsersTransport struct {
	t       *testing.T
	results []string
}

func (transport *projectedUsersTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	transport.t.Helper()
	if request.URL.Path != "/Users" || request.URL.Query().Get("attributes") != "emails.value" {
		transport.t.Fatalf("unexpected request %s", request.URL)
	}
	if request.Header.Get("X-Identity-Zone-Id") != "example-zone" ||
		request.Header.Get("Authorization") != "Bearer test" {
		transport.t.Fatal("request did not carry the expected zone and authorization headers")
	}
	if len(transport.results) == 0 {
		transport.t.Fatal("unexpected additional page request")
	}
	wantStart, wantCount := "1", "100"
	if len(transport.results) == 1 {
		wantStart, wantCount = "2", "1"
	}
	query := request.URL.Query()
	if query.Get("filter") != `userName eq "demo"` || query.Get("sortBy") != "userName" || query.Get("sortOrder") != "ascending" {
		transport.t.Fatalf("unexpected filter or sort query %s", request.URL.RawQuery)
	}
	if query.Get("startIndex") != wantStart || query.Get("count") != wantCount {
		transport.t.Fatalf("unexpected pagination query %s", request.URL.RawQuery)
	}
	body := transport.results[0]
	transport.results = transport.results[1:]
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}, nil
}

func TestListAllUserAttributesPagination(t *testing.T) {
	const firstPage = `{"startIndex":1,"itemsPerPage":1,"totalResults":2,"resources":[{"emails.value":["first@example.com"]}]}`
	for _, tc := range []struct {
		name       string
		secondPage string
		wantError  bool
	}{
		{"preserves both pages", `{"startIndex":2,"itemsPerPage":1,"totalResults":2,"resources":[{"emails.value":null}]}`, false},
		{"rejects a repeated page", firstPage, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := &projectedUsersTransport{t: t, results: []string{firstPage, tc.secondPage}}
			api, err := uaa.New("https://uaa.example.test", uaa.WithToken(&oauth2.Token{AccessToken: "test"}),
				uaa.WithClient(&http.Client{Transport: transport}), uaa.WithZoneID("example-zone"))
			if err != nil {
				t.Fatal(err)
			}
			users, err := api.ListAllUserAttributes(`userName eq "demo"`, "userName", "emails.value", "ascending")
			if tc.wantError {
				if err == nil || !strings.Contains(err.Error(), "invalid pagination") || users != nil {
					t.Fatalf("got users %s and error %v, want pagination error and no results", users, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(users) != 2 || string(users[0]) != `{"emails.value":["first@example.com"]}` ||
				string(users[1]) != `{"emails.value":null}` {
				t.Fatalf("unexpected projected users %s", users)
			}
		})
	}
}
