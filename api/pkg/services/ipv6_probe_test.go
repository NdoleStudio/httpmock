package services

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"syscall"
	"testing"

	"github.com/NdoleStudio/httpmock/pkg/models"
)

func TestIPv6MissingRouteHasNoHTTPStatus(t *testing.T) {
	p := NewIPv6Probe(nil)
	p.dial = func(context.Context, string, string) (net.Conn, error) {
		return nil, &net.OpError{Op: "dial", Net: "tcp6", Err: syscall.ENETUNREACH}
	}
	timeout := 5
	r := p.Run(context.Background(), models.IPv6Request{URL: "https://[2606:4700:4700::1111]", Method: "GET", TimeoutSeconds: &timeout})
	if r.Status != 0 || r.Outcome != "failure" || r.Error == nil || r.Error.Message != "Our backend server has no IPv6 network route to this destination." {
		t.Fatal(r)
	}
}

func TestIPv6ConnectTimeoutReportsAttemptButNotPeer(t *testing.T) {
	p := NewIPv6Probe(nil)
	p.dial = func(context.Context, string, string) (net.Conn, error) { return nil, context.DeadlineExceeded }
	ip := netip.MustParseAddr("2a01:4f8:c17:9e9c::1")
	p.lookup = func(context.Context, string, string) ([]netip.Addr, error) { return []netip.Addr{ip}, nil }
	timeout := 5
	r := p.Run(context.Background(), models.IPv6Request{URL: "https://200.httpmock.dev/", Method: "GET", TimeoutSeconds: &timeout})
	if !slices.Equal(r.ResolvedIPs, []netip.Addr{ip}) || !slices.Equal(r.AttemptedIPs, r.ResolvedIPs) || r.PeerIP != "" || r.Status != 0 || r.Error == nil || r.Error.Category != "timeout" || r.Error.Message != "The probe timed out during TCP connection setup." {
		t.Fatal(r)
	}
}

func TestIPv6BodyTimeoutPreservesPartialResponse(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Fixture", "partial")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("first bytes"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer fixture.Close()
	p := NewIPv6Probe(nil)
	p.dial = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", fixture.Listener.Addr().String())
	}
	timeout := 1
	r := p.Run(context.Background(), models.IPv6Request{URL: "http://[2606:4700:4700::1111]", Method: "GET", TimeoutSeconds: &timeout})
	if r.Status != http.StatusBadGateway || !slices.Contains(r.Headers, models.HeaderPair{Name: "X-Fixture", Value: "partial"}) || r.Body != "first bytes" || !r.Truncated {
		t.Fatalf("lost partial response: %+v", r)
	}
	if r.Outcome != "failure" || r.Error == nil || r.Error.Category != "timeout" || r.Error.Message != "The probe timed out during the response body read." {
		t.Fatalf("unexpected failure: %+v", r.Error)
	}
}

func TestIPv6Probe(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/binary" {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.(http.Flusher).Flush()
			_, _ = w.Write([]byte{1, 2, 3})
			return
		}
		w.Header().Add("Example", "one")
		w.Header().Add("Example", "two")
		w.WriteHeader(403)
		_, _ = w.Write([]byte("denied"))
	}))
	defer fixture.Close()
	p := NewIPv6Probe(nil)
	pub := netip.MustParseAddr("2606:4700:4700::1111")
	answers := []netip.Addr{pub, netip.IPv6Loopback()}
	p.lookup = func(context.Context, string, string) ([]netip.Addr, error) { return answers, nil }
	dials := 0
	p.dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
		dials++
		if addr == "[2606:4700:4700::1001]:8443" {
			return nil, errors.New("connection refused")
		}
		if network != "tcp6" || addr != "[2606:4700:4700::1111]:8443" {
			t.Fatal(network, addr)
		}
		return (&net.Dialer{}).DialContext(ctx, "tcp", fixture.Listener.Addr().String())
	}
	timeout := 5
	r := models.IPv6Request{URL: "http://example.test:8443/path", Method: "GET", TimeoutSeconds: &timeout}
	if result := p.Run(context.Background(), r); result.Error == nil || dials != 0 || len(result.ResolvedIPs) != 0 || len(result.AttemptedIPs) != 0 {
		t.Fatal(result, dials)
	}
	answers = []netip.Addr{netip.MustParseAddr("2606:4700:4700::1001"), pub}
	result := p.Run(context.Background(), r)
	if !slices.Equal(result.ResolvedIPs, answers) || !slices.Equal(result.AttemptedIPs, answers) || result.PeerIP == "" {
		t.Fatal(result)
	}
	if result.Status != 403 || result.Body != "denied" || result.Outcome != "response" || dials != 2 {
		t.Fatal(result, dials)
	}
	r.URL = "http://example.test:8443/binary"
	result = p.Run(context.Background(), r)
	if result.Encoding != "base64" || result.Body != "AQID" || !slices.Contains(result.Headers, models.HeaderPair{Name: "Transfer-Encoding", Value: "chunked"}) {
		t.Fatal(result)
	}
}
