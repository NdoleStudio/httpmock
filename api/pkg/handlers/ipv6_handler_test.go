package handlers

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NdoleStudio/httpmock/pkg/models"
	"github.com/NdoleStudio/httpmock/pkg/validators"
	"github.com/gofiber/fiber/v2"
)

func TestIPv6Route(t *testing.T) {
	app := fiber.New()
	probes := 0
	RegisterIPv6Route(app, "api.test", validators.NewIPv6HandlerValidator(func(_ context.Context, s string) (bool, error) { return s == "valid", nil }), func(context.Context, models.IPv6Request) models.IPv6Result {
		probes++
		return models.IPv6Result{Outcome: "response", Status: 403}
	})
	for _, c := range []struct {
		body   string
		status int
	}{{`{"url":""}`, 422}, {`{"url":"example.org"}`, 403}, {`{"url":"example.org","token":"valid"}`, 200}} {
		req := httptest.NewRequest("POST", "https://api.test/ipv6", strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		res, e := app.Test(req)
		if e != nil || res.StatusCode != c.status {
			t.Fatalf("%v %v", res, e)
		}
		res.Body.Close()
	}

	if probes != 1 {
		t.Fatal(probes)
	}
}

func TestIPv6ConcurrentSubmissions(t *testing.T) {
	app := fiber.New()
	entered := make(chan struct{}, 101)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	RegisterIPv6Route(app, "api.test", validators.NewIPv6HandlerValidator(func(context.Context, string) (bool, error) { entered <- struct{}{}; <-release; return false, nil }), nil)
	request := func() int {
		req := httptest.NewRequest("POST", "https://api.test/ipv6", strings.NewReader(`{"url":"example.org"}`))
		req.Header.Set("Content-Type", "application/json")
		res, e := app.Test(req, 5000)
		if e != nil {
			return 0
		}
		res.Body.Close()
		return res.StatusCode
	}
	done := make(chan int, 100)
	for i := 0; i < 100; i++ {
		go func() { done <- request() }()
	}
	for i := 0; i < 100; i++ {
		select {
		case <-entered:
		case <-time.After(4 * time.Second):
			t.Fatal("did not admit 100 requests")
		}
	}
	if status := request(); status != 503 {
		t.Fatalf("overflow: %d", status)
	}
	unblock()
	for i := 0; i < 100; i++ {
		if status := <-done; status != 403 {
			t.Fatalf("verification: %d", status)
		}
	}
	if status := request(); status != 403 {
		t.Fatalf("slot not released: %d", status)
	}
}
