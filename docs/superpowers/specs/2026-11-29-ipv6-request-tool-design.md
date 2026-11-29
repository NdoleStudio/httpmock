# IPv6 HTTP request tool

`ipv6.httpmock.dev` lets a developer send a single HTTP request from the
HTTPMock server over IPv6, even if their own device has only IPv4. The tool
reports what happened on that connection; it does not grade an endpoint
or claim that the user's own IPv6 connection works.

## Request and result

- Keep the method, URL, and Send button together. Always show **Body**,
  **Headers**, and **Settings** tabs immediately below the URL. No Advanced
  Options toggle. Switching tabs preserves their contents.
- Body accepts free-form text without reformatting or assuming JSON. Headers
  provides add/remove Name and Value rows, including repeated names. Settings
  contains the whole-request timeout: 5 seconds by default, 30 seconds max.
- Accept HTTP and HTTPS URLs with paths, query strings, and custom ports.
  Proposed defaults: GET, HTTPS for a bare domain, Body selected. Offer GET,
  POST, PUT, DELETE, PATCH, HEAD, OPTIONS, and QUERY. No tunneling or upgrades.
- Hide the response panel until the first Send. On each Send, immediately
  clear the previous result, including headers, body, status, timing, and
  errors. While waiting, show only the current request's progress; never
  restore stale results. Disable the Send button from submission (including
  Turnstile verification) until the request finishes. Re-enable it on every
  outcome, including validation errors, network errors, and timeouts.
- Return structured backend validation errors identifying the field (and
  row index and key/value field for headers). Mark invalid inputs with a red
  border, `aria-invalid`, and associated inline error text. Open the tab
  containing the first invalid input and focus it. Keep non-field errors,
  such as a failed Turnstile verification, visible near Send. Preserve all
  entered values so the user can correct and retry.
- Keep the response below the form. Show the actual remote IPv6 address, elapsed
  time, and linked HTTP status above Body and Headers tabs. Link each standard
  status to its MDN status page; use the MDN status index for unknown codes.
  Show repeated response headers separately. Render remote content as inert
  text, never as a live HTML preview.
- An upstream `403` or `500` is a received HTTP response: show the code,
  headers, and body. A DNS, connect, TLS, or timeout error is a failed
  request: show the reason and any available connection details, never a
  made-up upstream status. Return redirects as received rather than following
  them. Display incomplete bodies distinctly from complete ones.

## Frontend and API

Use a new top-level `ipv6` directory as a standalone Cloudflare Pages site.
The proposed implementation is static HTML, local CSS, and vanilla JavaScript:
no React, CSS framework, package installation, or Pages build needed. Use
labeled form controls, keyboard-operable tabs, and a narrow-screen layout.
Cloudflare Turnstile is the only required external script.

Register public `POST /ipv6` on `api.httpmock.dev` in the existing Fiber API;
keep outbound HTTP and Turnstile verification separate from the handler.
Accept JSON containing the URL, method, raw text body, header pairs, timeout
in seconds, and invisible Turnstile token. Return structured JSON with an
outcome, peer address when known, elapsed milliseconds, optional upstream
status, header pairs, body preview, truncation flag, and optional failure
category/message. Keep the API's own HTTP status separate from upstream
status. Time the outbound attempt, not captcha verification. No persistence,
request history, accounts, or changes to the existing Next.js frontend.

## Public service boundaries

- Verify each fresh token server-side with Cloudflare Siteverify, including
  expected hostname and action. Fail closed before target DNS or HTTP if
  verification fails or is unavailable. Never expose the secret on Pages.
  **No rate limiting in v1.** Turnstile is a submission check, not a
  guarantee against high traffic.
- Allow 100 in-flight submissions per API process, shared across callers.
  Reject excess submissions immediately with 503 before Turnstile verification;
  release the slot on every outcome. No requests-per-second quota.
- Only dial validated public IPv6 addresses. Reject local, special-purpose,
  translation, and infrastructure destinations, including the deployment's
  own internal networks even if globally numbered. Resolve once per attempt
  and dial the checked address, keeping the URL hostname for TLS validation.
  Disable proxies, IPv4 fallback, automatic redirects, and connection upgrades.
  Run on the existing API host, not a separate worker. Before enabling the
  route, the operator supplies deployment-specific blocked ranges and verifies
  that the host's network policy prevents outbound probes of internal services.
- Enforce limits server-side. Proposed starting values: timeout 1-30 seconds
  including DNS and body reads, 64 KiB request body, 32 custom header pairs
  totaling at most 16 KiB, 64 KiB upstream response headers, and 256 KiB
  response body preview. Reject oversized input; label a clipped preview.
  Return binary previews as labeled base64. Reject malformed headers and
  attempts to override routing, framing, or hop-by-hop fields.
- Allow the Pages origin to call the route without credentials. Never forward
  browser cookies or server credentials. Do not retain or log supplied header
  values, bodies, URL query strings, or tokens; check tracing as well as logs.

## Delivery and acceptance

The owner creates the Pages project and custom domain. Document publishing
the static directory, configuring the public site key and backend secret,
and verifying that the deployed API has working IPv6 DNS and outbound
connectivity. No live deployment is assumed. The builder owns internal type
names, styling details, and test fixtures.

Acceptance should distinguish an upstream error status from a transport
failure, preserve raw text and repeated headers across tabs, honor a custom
port, stop at a redirect, and enforce time and size limits. Invalid Turnstile
tokens and disallowed destinations must never reach an outbound target.
Exercise network behavior with controlled fixtures rather than depending on
public endpoints in CI.
