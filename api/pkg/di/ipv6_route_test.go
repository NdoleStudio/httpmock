package di

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestIPv6RouteWithoutExtraBlockedRanges(t *testing.T) {
	t.Setenv("IPV6_PROBE_ENABLED", "true")
	t.Setenv("APP_HOSTNAME", "api.test")
	t.Setenv("TURNSTILE_SECRET_KEY", "fixture")
	t.Setenv("IPV6_BLOCKED_CIDRS", "")
	app := fiber.New()
	new(Container).registerIPv6(app)
	res, err := app.Test(httptest.NewRequest(http.MethodOptions, "https://api.test/ipv6", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight returned %d", res.StatusCode)
	}
}
