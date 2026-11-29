# IPv6 HTTP Request Tool Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let a visitor submit one HTTP request over IPv6 and inspect the actual peer, timing, status, headers, and body.

**Architecture:** Cloudflare Pages serves a static client. The existing Go API validates input, verifies a fresh Turnstile token, and runs a bounded HTTP exchange on an isolated IPv6 egress path; no separate worker or database.

**Tech Stack:** Fiber v2, Go standard library networking, HTML, local CSS, vanilla JavaScript, invisible Cloudflare Turnstile.

**Spec:** [Approved design](../specs/2026-11-29-ipv6-request-tool-design.md)

## Global Constraints

- Public `POST /ipv6` on the API hostname only. Limit simultaneous submissions to 100 per process before verification; no requests-per-second quota.
- HTTP/HTTPS, public IPv6, custom ports; no proxies, redirects, upgrades, or IPv4 fallback.
- Default 5 seconds, range 1-30 seconds; 64 KiB request body, 32 custom header pairs totaling at most 16 KiB, 64 KiB upstream response headers, 256 KiB response body preview.
- No request persistence or sensitive telemetry. No React, framework, dependency installation or build for Pages; no changes to the Next.js frontend.
- Opt in only after host egress isolation and deployment-specific blocked ranges are verified. No live deployment as part of implementation.

## Review Focus

- Bare domain with a custom port and query must retain both (task 1).
- Mixed DNS answers must not allow a prohibited address to reach the dialer (task 2).
- Body-read failure after HTTP headers must not erase the status or misrepresent the preview as complete (task 2).
- Origin-specific preflight must not inherit Fiber's existing wildcard CORS (task 3).
- A failed second submission must not leave the first result visible or trap the Send button disabled (task 4).

---

### Task 1: Wire contract and field validation

**Files:** Create `api/pkg/models/ipv6.go`, `api/pkg/validators/ipv6.go`, and `api/pkg/validators/ipv6_test.go`. All Go commands below run from `api`.

**Interfaces:** `models.IPv6Request{URL, Method, Body, Token string; Headers []HeaderPair; TimeoutSeconds *int}`; `HeaderPair{Name, Value string}`. `validators.ValidateIPv6Request(r models.IPv6Request) (models.IPv6Request, []models.FieldError)` returns normalized input and issues `{field,message}`. Use lower camel case for wire keys, `url` for URL. Field paths such as `headers[1].name` use original row indices.

- [ ] Write `TestValidateIPv6Request` table cases: `example.org:8443/path?q=a → https://example.org:8443/path?q=a`; absent method/timeout → GET/5; `0,31 → timeoutSeconds`; `1,30 → valid`. Preserve body whitespace and duplicate headers. Verify invalid second row → `headers[1].name`, not `headers[0].name`. Check each size/count boundary and one over.
- [ ] Run `go test ./pkg/validators -run TestValidateIPv6Request`; expect missing contract/validator.
- [ ] Implement the contract and validation: allow GET/HEAD/POST/PUT/PATCH/DELETE/OPTIONS; reject credentials, invalid schemes/ports, malformed header names/values, routing/framing, proxy and hop-by-hop fields. Count bytes, not Unicode characters. Keep submitted tokens separate from outbound headers.
- [ ] Rerun the same command; expect PASS. Commit `feat: define and validate IPv6 request inputs`.

### Task 2: Bounded outbound exchange

**Files:** Create `api/pkg/services/ipv6_probe.go`, `ipv6_destination.go`, and corresponding `_test.go` files in the same directory; extend `api/pkg/models/ipv6.go`.

**Interfaces:** `(*IPv6Probe).Run(ctx context.Context, r models.IPv6Request) models.IPv6Result`, consuming task 1's normalized input. Inject a resolver, dial function and blocked `[]netip.Prefix` at construction. `IPv6Result` JSON keys: `outcome` (`response`/`failure`), `elapsedMs`, optional `peerIp`, `status`, `headers` (pairs), `body`, `encoding` (`text`/`base64`), `truncated`, optional `error:{category,message}`.

- [ ] Write `TestIPv6Destination` with controlled DNS: only A records → zero dials; mixed allowed/blocked → reject whole answer with zero dials; changed second lookup → no second lookup; verify literal, special-purpose, translation, and operator-blocked prefixes. Custom port must reach the injected dialer unchanged.
- [ ] Write `TestIPv6Probe` with controlled connections: 403 with repeated headers → `response`, 403 and both values; 302 → one request; TLS mismatch → failure; timeout during body → original status and incomplete preview; exactly 256 KiB → not clipped, one byte over → clipped. Check peer from actual connection, malformed/binary data as base64, header cap, deadline across DNS and reads, and no retry of mutating requests.
- [ ] Run `go test ./pkg/services -run TestIPv6`; expect missing implementation.
- [ ] Implement a request-scoped transport with a validated, pinned IPv6 peer, original TLS hostname and normal certificate checks. Limit resolution and all I/O with one context deadline. Permit only public routable IPv6, excluding special-purpose ranges and configured infrastructure. No cookie jar, ambient proxy, compression negotiation, upgrade or connection reuse across users. Capture only bounded bytes, and return sanitized categories (`destination`, `dns`, `connect`, `tls`, `timeout`, `read`) without raw URLs. Never execute a second hop.
- [ ] Rerun the same tests; expect PASS without internet access. Commit `feat: perform bounded public IPv6 HTTP exchanges`.

### Task 3: Turnstile, routing and isolated launch

**Files:** Create `api/pkg/services/turnstile.go`, `api/pkg/handlers/ipv6_handler.go`, and matching tests. Modify `api/pkg/di/container.go` (App middleware and route wiring) and `api/pkg/di/config.go` (feature configuration).

**Interfaces:** `(*TurnstileVerifier).Verify(ctx context.Context, token string) error`, with distinct rejected/unavailable errors. `(*IPv6Handler).Handle(c *fiber.Ctx) error` accepts task 1 JSON and invokes task 2 only after successful verification. On a completed attempt return HTTP 200 with `IPv6Result`, never use the remote status as the API status. Input errors: 422 `{errors:[{field,message}]}`; malformed/oversized JSON: 400/413; verification rejected/unavailable: 403/503 `{message}`.

- [ ] Write `TestTurnstileVerifier` using a local Siteverify fixture: success requires `success=true`, hostname `ipv6.httpmock.dev`, action `ipv6_request`. Missing, expired/reused, timeout, malformed reply and wrong hostname/action all fail closed.
- [ ] Write `TestIPv6Route` with verifier/probe spies: invalid input/token → no probe; valid token → one probe; upstream 403 → API 200. Exercise actual CORS middleware order: only the Pages origin receives permission for this route, mock subdomains never invoke it, and unrelated routes keep existing behavior. Disabled route does not probe.
- [ ] Run `go test ./pkg/services ./pkg/handlers ./pkg/di -run 'TestTurnstile|TestIPv6Route'`; expect missing implementation. Put routing integration tests in `api/pkg/di/ipv6_route_test.go` using the same registration helper as production without DB startup.
- [ ] Implement explicit `IPV6_PROBE_ENABLED` (default false), `TURNSTILE_SECRET_KEY`, `IPV6_BLOCKED_CIDRS`; refuse enabled startup on absent or invalid required configuration. Verify over HTTPS with a fixed Siteverify URL, short independent timeout, no sensitive logging. Cap the JSON envelope at 1 MiB before decoding. Register a hostname/path-specific preflight and handler before global CORS; preserve all other routing. Exclude supplied data from logs, errors and span attributes; check the shared otelfiber middleware. Return `Cache-Control: no-store`.
- [ ] Rerun targeted tests and `go build ./...`; expect success. Commit `feat: expose the Turnstile-protected IPv6 API`.

### Task 4: Static request console and deployment handoff

**Files:** Create `ipv6/index.html`, `ipv6/styles.css`, `ipv6/app.js`, `ipv6/config.js`, `ipv6/README.md` and `tests/ipv6/console.test.mjs` (outside Pages output).

**Interfaces:** Frontend posts task 1's contract to `https://api.httpmock.dev/ipv6`, consumes task 3's success/error shapes. `config.js` contains public site key and API URL only. Use injected token/fetch/render functions for deterministic submission lifecycle tests; no runtime framework or build.

- [ ] Write `Test` cases with Node's built-in runner: two sends during one pending token → one fetch; second send after success clears result before token resolution; rejected token, rejected fetch, 422 and timeout → Send enabled and no stale result; `headers[1].value` → Headers tab and correct input. Exercise fresh tokens and widget reset on retry.
- [ ] Run `node --test tests\ipv6\console.test.mjs` from the repo root; expect missing implementation.
- [ ] Implement labeled URL/method/Send row, persistent Body/Headers/Settings panels, editable header rows, timeout and separate response tabs. Use accessible keyboard navigation and a responsive layout. Initially hide results. Clear results/errors and disable Send synchronously; handle widget load/error/expiry and bounded fetch failure; always restore Send. Distinguish rejected input from a completed remote response. Use inline linked errors, red borders, `aria-invalid`, first-error focus and a form-level fallback. Render values with `textContent`, label clipped/binary previews, link known statuses to MDN and unknown ones to its index.
- [ ] Rerun the Node tests. In a browser with controlled API/token responses, verify keyboard tabs preserve input; screenshot-width and narrow layouts remain usable; a delayed second response, 403, timeout, indexed header error, and inert HTML body match the spec. Verify raw POST content and repeated headers end-to-end using controlled fixtures. No public target is required in CI.
- [ ] Document Pages output `ipv6`, no build command, invisible widget domain/action, public key vs backend secret, API environment, verified IPv6 DNS/egress and network isolation before enablement. Include a post-deploy smoke check against an operator-owned endpoint. Commit `feat: add static IPv6 request console and launch guide`.
