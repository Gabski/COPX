package ui

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"copx/internal/engine"
)

func TestServesStateToLocalRequestsOnly(t *testing.T) {
	s, url, err := Start(0, "demo")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Publish(engine.Snapshot{Memory: []engine.Value{{Name: "mood", Value: "calm"}}})

	get := func(path, host string) (int, string) {
		req, err := http.NewRequest(http.MethodGet, url+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if host != "" {
			req.Host = host
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}
	if code, body := get("/state", ""); code != 200 || !strings.Contains(body, `"project":"demo"`) || !strings.Contains(body, `"mood"`) {
		t.Errorf("state: %d %s", code, body)
	}
	if code, body := get("/", ""); code != 200 || !strings.Contains(body, "<title>") {
		t.Errorf("page: %d", code)
	}
	if code, _ := get("/state", "evil.example:80"); code != 403 {
		t.Errorf("a foreign host got %d", code)
	}
}
