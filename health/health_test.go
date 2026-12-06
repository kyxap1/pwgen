package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthzStatusHandlerLoopbackOnly(t *testing.T) {
	cases := []struct {
		remote string
		code   int
		health int
	}{
		{"203.0.113.7:4321", http.StatusForbidden, http.StatusOK},
		{"[::1]:4321", http.StatusOK, http.StatusServiceUnavailable},
		{"127.0.0.1:4321", http.StatusOK, http.StatusOK},
		{"garbage", http.StatusForbidden, http.StatusOK},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/healthz/status", nil)
		r.RemoteAddr = c.remote
		w := httptest.NewRecorder()
		HealthzStatusHandler(w, r)
		if w.Code != c.code || HealthzStatus() != c.health {
			t.Errorf("%s: code %d health %d, want %d %d", c.remote, w.Code, HealthzStatus(), c.code, c.health)
		}
	}
}
