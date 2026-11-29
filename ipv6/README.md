# IPv6 HTTP console

Publish `ipv6` as a static Cloudflare Pages output directory with no build
command. Attach `ipv6.httpmock.dev`. Create an **invisible** Turnstile widget
for that hostname and put the public site key in `config.js`. The secret
belongs only on the API host.

Before enabling the route, verify outbound IPv6 DNS, routing, and firewall
isolation on the API host. The egress firewall must deny access to internal
services, infrastructure, and any network-specific address translation ranges.
Set `APP_HOSTNAME=api.httpmock.dev`, `TURNSTILE_SECRET_KEY`, and
`IPV6_BLOCKED_CIDRS` (comma-separated IPv6 prefixes covering deployment
infrastructure). Then set `IPV6_PROBE_ENABLED=true` and restart the API.
Leave the flag unset to keep the route disabled. Each process admits 100
in-flight submissions, including verification; excess requests receive 503.

Check with an operator-owned HTTPS endpoint with an AAAA record: confirm the
displayed peer, status, headers and body. Repeat with an IPv4-only endpoint:
the tool must report an IPv6 failure rather than falling back.
