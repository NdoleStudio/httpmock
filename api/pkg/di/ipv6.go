package di

import (
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/NdoleStudio/httpmock/pkg/handlers"
	"github.com/NdoleStudio/httpmock/pkg/services"
	"github.com/gofiber/fiber/v2"
)

func registerIPv6(app *fiber.App) {
	value := os.Getenv("IPV6_PROBE_ENABLED")
	if value == "" {
		return
	}
	on, err := strconv.ParseBool(value)
	if err != nil {
		panic("invalid IPV6_PROBE_ENABLED")
	}
	if !on {
		return
	}
	host, secret := os.Getenv("APP_HOSTNAME"), os.Getenv("TURNSTILE_SECRET_KEY")
	if host == "" || strings.TrimSpace(secret) == "" {
		panic("IPv6 probe requires APP_HOSTNAME and TURNSTILE_SECRET_KEY")
	}
	var prefixes []netip.Prefix
	for _, s := range strings.Split(os.Getenv("IPV6_BLOCKED_CIDRS"), ",") {
		p, e := netip.ParsePrefix(strings.TrimSpace(s))
		if e != nil || !p.Addr().Is6() {
			panic("invalid IPv6 prefix in IPV6_BLOCKED_CIDRS")
		}
		prefixes = append(prefixes, p)
	}
	handlers.RegisterIPv6Route(app, host, services.NewTurnstileVerifier(secret).Verify, services.NewIPv6Probe(prefixes).Run)
}
