# IPv6 HTTP console

Create a Cloudflare Pages **Direct Upload** project with production branch
`main` and attach `ipv6.httpmock.dev`. Create an **invisible** Turnstile
widget for that hostname. In GitHub Actions settings, set repository variables
`IPV6_PAGES_PROJECT` (the project name) and `IPV6_TURNSTILE_SITE_KEY` (public
key). The workflow inherits `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_API_TOKEN`
from organization secrets. The token needs Cloudflare Pages edit access for
that account.
The Turnstile verification secret belongs only on the API host.

The `ipv6-pages` CI job tests and packages the static assets on pull requests
and merge groups without deployment credentials. Pushes to `main` inject the
public key into the packaged `config.js` and publish to Cloudflare Pages.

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
