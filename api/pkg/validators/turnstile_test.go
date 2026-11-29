package validators

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTurnstileVerifier(t *testing.T) {
	t.Run("provider failure", func(t *testing.T) {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"success":false,"error-codes":["internal-error"]}`))
		}))
		defer s.Close()
		v := NewTurnstileVerifier("secret")
		v.endpoint = s.URL
		if ok, err := v.Verify(context.Background(), "token"); ok || err == nil {
			t.Fatal(ok, err)
		}
	})
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{`{"success":true,"hostname":"ipv6.httpmock.dev","action":"ipv6_request"}`, true},
		{`{"success":true,"hostname":"other","action":"ipv6_request"}`, false},
		{`{"success":false}`, false},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.FormValue("response") != "token" || r.FormValue("secret") != "secret" {
				t.Error("wrong verification form")
			}
			_, _ = w.Write([]byte(tc.body))
		}))
		v := NewTurnstileVerifier("secret")
		v.endpoint = s.URL
		got, e := v.Verify(context.Background(), "token")
		s.Close()
		if got != tc.valid || e != nil {
			t.Fatal(got, e)
		}
	}
}
