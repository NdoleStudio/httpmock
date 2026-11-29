# IPv6 HTTP console

Create a Cloudflare Pages **Direct Upload** project with production branch
`main` and attach `ipv6.httpmock.dev`. Create an **invisible** Turnstile
widget for that hostname. In GitHub Actions settings, set repository variables
`IPV6_PAGES_PROJECT` (the project name) and `IPV6_TURNSTILE_SITE_KEY` (public
key). The workflow inherits `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_API_TOKEN`
from organization secrets. The token needs Cloudflare Pages edit access for
that account.
The Turnstile verification secret belongs only on the API host.

Pull requests and merge groups run **Test IPv6 Tool** and **Test API** without
deployment credentials. After a PR merges into `main`, both tests run on the
merged revision. When both pass, **Deploy IPv6 Tool** packages the site with
the production public key and publishes to Cloudflare Pages; **Deploy API**
builds, publishes, and rolls out the Docker image.

Before enabling the route, verify outbound IPv6 DNS, routing, and firewall
isolation on the API host. The egress firewall must deny access to internal
services, infrastructure, and any network-specific address translation ranges.
Set `APP_HOSTNAME=api.httpmock.dev`, `TURNSTILE_SECRET_KEY`, and
`IPV6_PROBE_ENABLED=true`, then recreate the API container.
`IPV6_BLOCKED_CIDRS` is optional: omit it to allow public IPv6 destinations
without additional exclusions, or list comma-separated IPv6 prefixes to block.
It does not select or disable the server's outbound IPv6 address.
Leave the flag unset to keep the route disabled. Each process admits 100
in-flight submissions, including verification; excess requests receive 503.

Check with an operator-owned HTTPS endpoint with an AAAA record: confirm the
displayed peer, status, headers and body. Repeat with an IPv4-only endpoint:
the tool must report an IPv6 failure rather than falling back.
