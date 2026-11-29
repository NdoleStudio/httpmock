package services

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/NdoleStudio/httpmock/pkg/models"
)

type IPv6Probe struct {
	blocked []netip.Prefix
	lookup  func(context.Context, string, string) ([]netip.Addr, error)
	dial    func(context.Context, string, string) (net.Conn, error)
}

func NewIPv6Probe(blocked []netip.Prefix) *IPv6Probe {
	return &IPv6Probe{blocked: blocked, lookup: net.DefaultResolver.LookupNetIP, dial: (&net.Dialer{}).DialContext}
}

var (
	publicAllocation = netip.MustParsePrefix("2000::/3")
	specialIPv6      = []netip.Prefix{
		netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
		netip.MustParsePrefix("2620:4f:8000::/48"),
	}
)

func (p *IPv6Probe) allowed(a netip.Addr) bool {
	if a.Zone() != "" || !publicAllocation.Contains(a) {
		return false
	}
	for _, prefix := range specialIPv6 {
		if prefix.Contains(a) {
			return false
		}
	}
	for _, prefix := range p.blocked {
		if prefix.Contains(a) {
			return false
		}
	}
	return true
}

func (p *IPv6Probe) Run(parent context.Context, r models.IPv6Request) (result models.IPv6Result) {
	start := time.Now()
	defer func() { result.ElapsedMs = time.Since(start).Milliseconds() }()
	ctx, cancel := context.WithTimeout(parent, time.Duration(*r.TimeoutSeconds)*time.Second)
	defer cancel()
	fail := func(category, msg string, cause error) models.IPv6Result {
		var netErr net.Error
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			category, msg = "cancelled", "The probe was cancelled."
		case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(cause, context.DeadlineExceeded), errors.As(cause, &netErr) && netErr.Timeout():
			stage := map[string]string{"dns": "DNS lookup", "connect": "TCP connection setup", "tls": "the TLS handshake", "http": "the HTTP exchange before response headers arrived", "read": "the response body read"}[category]
			msg = "The probe timed out."
			if stage != "" {
				msg = "The probe timed out during " + stage + "."
			}
			category = "timeout"
		}
		result.Outcome = "failure"
		result.Error = &models.ProbeError{Category: category, Message: msg}
		return result
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, r.URL, strings.NewReader(r.Body))
	if err != nil {
		return fail("destination", "Invalid destination URL.", err)
	}
	host := req.URL.Hostname()
	var addrs []netip.Addr
	if literal, e := netip.ParseAddr(host); e == nil {
		addrs = []netip.Addr{literal}
	} else {
		addrs, err = p.lookup(ctx, "ip6", host)
		if err != nil || len(addrs) == 0 {
			return fail("dns", "DNS did not return a usable IPv6 address.", err)
		}
	}
	for _, a := range addrs {
		if !p.allowed(a) {
			return fail("destination", "Destination is not a permitted public IPv6 address.", nil)
		}
	}
	result.ResolvedIPs = addrs
	port := req.URL.Port()
	if port == "" {
		if req.URL.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	var peer atomic.Pointer[string]
	var attempted atomic.Int32
	var tlsStarted atomic.Bool
	var tlsComplete atomic.Bool
	var tlsFailed atomic.Bool
	tr := &http.Transport{
		DisableCompression: true, DisableKeepAlives: true, MaxResponseHeaderBytes: 64 << 10,
		DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
			deadline, _ := ctx.Deadline()
			var lastErr error
			for i, ip := range addrs {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				budget := time.Until(deadline) / time.Duration(len(addrs)-i)
				attempt, stop := context.WithTimeout(ctx, budget)
				attempted.Store(int32(i + 1))
				conn, err := p.dial(attempt, "tcp6", net.JoinHostPort(ip.String(), port))
				stop()
				if err != nil {
					lastErr = err
					continue
				}
				addr, _, _ := net.SplitHostPort(conn.RemoteAddr().String())
				peer.Store(&addr)
				return conn, nil
			}
			return nil, lastErr
		},
	}
	defer tr.CloseIdleConnections()
	for _, h := range r.Headers {
		req.Header.Add(h.Name, h.Value)
	}
	trace := &httptrace.ClientTrace{TLSHandshakeStart: func() { tlsStarted.Store(true) }, TLSHandshakeDone: func(_ tls.ConnectionState, e error) { tlsFailed.Store(e != nil); tlsComplete.Store(e == nil) }}
	req = req.WithContext(httptrace.WithClientTrace(ctx, trace))
	resp, err := tr.RoundTrip(req)
	result.AttemptedIPs = addrs[:attempted.Load()]
	if addr := peer.Load(); addr != nil {
		result.PeerIP = *addr
	}
	if err != nil {
		if tlsFailed.Load() || tlsStarted.Load() && !tlsComplete.Load() {
			return fail("tls", "TLS negotiation or certificate verification failed.", err)
		}
		switch {
		case errors.Is(err, syscall.ENETUNREACH):
			return fail("connect", "Our backend server has no IPv6 network route to this destination.", err)
		case errors.Is(err, syscall.EHOSTUNREACH):
			return fail("connect", "Our backend server could not reach the destination host over IPv6.", err)
		case errors.Is(err, syscall.ECONNREFUSED):
			return fail("connect", "The IPv6 connection was refused on the requested port.", err)
		}
		if result.PeerIP != "" {
			return fail("http", "Connected over IPv6, but no HTTP response headers were received.", err)
		}
		return fail("connect", "Could not establish a TCP connection to the destination over IPv6.", err)
	}
	defer resp.Body.Close()
	result.Status = resp.StatusCode
	if resp.StatusCode == http.StatusSwitchingProtocols {
		return fail("destination", "Protocol upgrades are not supported.", nil)
	}
	result.Outcome = "response"
	for _, encoding := range resp.TransferEncoding {
		result.Headers = append(result.Headers, models.HeaderPair{Name: "Transfer-Encoding", Value: encoding})
	}
	for k, vs := range resp.Header {
		for _, v := range vs {
			result.Headers = append(result.Headers, models.HeaderPair{Name: k, Value: v})
		}
	}
	const limit = 256 << 10
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if len(b) > limit {
		b = b[:limit]
		result.Truncated = true
	}
	result.Encoding = "text"
	media := strings.ToLower(strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0]))
	binary := media == "application/octet-stream" || strings.HasPrefix(media, "image/") && media != "image/svg+xml" || strings.HasPrefix(media, "audio/") || strings.HasPrefix(media, "video/") || resp.Header.Get("Content-Encoding") != ""
	control := bytes.IndexFunc(b, func(r rune) bool { return r < 32 && r != '\t' && r != '\r' && r != '\n' || r == 127 })
	if !binary && utf8.Valid(b) && control < 0 {
		result.Body = string(b)
	} else {
		result.Encoding = "base64"
		result.Body = base64.StdEncoding.EncodeToString(b)
	}
	if err != nil {
		result.Truncated = true
		return fail("read", "Response body was not received completely.", err)
	}
	return result
}
