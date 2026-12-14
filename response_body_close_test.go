package uaa

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type closeTestBody struct {
	io.Reader
	closed bool
}

func (b *closeTestBody) Close() error { b.closed = true; return nil }

type closeTestTransport struct {
	body   *closeTestBody
	status int
}

func (t closeTestTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: t.status, Body: t.body, Header: make(http.Header)}, nil
}

type failedReader struct{}

func (failedReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestResponseBodiesAreClosed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		health bool
		status int
		reader io.Reader
	}{
		{"health success", true, http.StatusOK, strings.NewReader("ok")},
		{"health failure", true, http.StatusInternalServerError, strings.NewReader("error")},
		{"request success", false, http.StatusOK, strings.NewReader("ok")},
		{"request failure status", false, http.StatusInternalServerError, strings.NewReader("error")},
		{"request read failure", false, http.StatusOK, failedReader{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &closeTestBody{Reader: tc.reader}
			target, _ := url.Parse("https://example.com")
			a := &API{TargetURL: target, Client: &http.Client{Transport: closeTestTransport{body, tc.status}}}
			if tc.health {
				_, _ = a.IsHealthy()
			} else {
				req, _ := http.NewRequest(http.MethodGet, target.String(), nil)
				_, _ = a.doAndRead(req, true)
			}
			if !body.closed {
				t.Error("response body was not closed")
			}
		})
	}
}
