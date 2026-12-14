package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunRequestForwardsEnableLastModFlag(t *testing.T) {
	tests := []struct {
		enableLastMod bool
		want          string
	}{
		{enableLastMod: false, want: "false"},
		{enableLastMod: true, want: "true"},
	}

	for _, tt := range tests {
		var got string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = r.URL.Query().Get("enable_lastmod")
		}))

		previousEndpoint := endpoint
		endpoint = server.URL + "/sitemap/v2/"

		doRequest("aHR0cHM6Ly9leGFtcGxlLmNvbQ==", "", 3, -1, false, tt.enableLastMod)

		endpoint = previousEndpoint
		server.Close()

		if got != tt.want {
			t.Errorf("enableLastMod %v: enable_lastmod = %q, want %q", tt.enableLastMod, got, tt.want)
		}
	}
}
