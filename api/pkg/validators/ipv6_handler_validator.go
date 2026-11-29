package validators

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/NdoleStudio/httpmock/pkg/models"
	"golang.org/x/net/http/httpguts"
)

var explicitURLScheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)

var ErrTurnstileRejected = errors.New("Turnstile verification rejected")

type IPv6HandlerValidator struct {
	verify func(context.Context, string) (bool, error)
}

func NewIPv6HandlerValidator(verify func(context.Context, string) (bool, error)) *IPv6HandlerValidator {
	return &IPv6HandlerValidator{verify: verify}
}

func (v *IPv6HandlerValidator) ValidateRequest(ctx context.Context, input models.IPv6Request) (models.IPv6Request, []models.FieldError, error) {
	token := input.Token
	input.Token = ""
	r, issues := validateIPv6Fields(input)
	if len(issues) != 0 {
		return r, issues, nil
	}
	valid, err := v.verify(ctx, token)
	if err != nil {
		return r, nil, err
	}
	if !valid {
		return r, nil, ErrTurnstileRejected
	}
	return r, nil, nil
}

func validateIPv6Fields(r models.IPv6Request) (models.IPv6Request, []models.FieldError) {
	var issues []models.FieldError
	add := func(field, message string) {
		issues = append(issues, models.FieldError{Field: field, Message: message})
	}
	r.URL = strings.TrimSpace(r.URL)
	if !explicitURLScheme.MatchString(r.URL) {
		r.URL = "https://" + r.URL
	}
	_, authority, _ := strings.Cut(r.URL, "://")
	if end := strings.IndexAny(authority, "/?#"); end >= 0 {
		authority = authority[:end]
	}
	u, err := url.ParseRequestURI(r.URL)
	if !strings.Contains(authority, "@") && !strings.HasPrefix(authority, "[") && strings.Count(authority, ":") > 1 {
		add("url", "Enclose an IPv6 address in square brackets.")
	} else if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(u.Host, "%\\") || strings.Contains(r.URL, "#") {
		add("url", "Enter a public HTTP or HTTPS URL without credentials or a fragment.")
	} else if strings.HasPrefix(authority, "[") && !isIPv6Literal(u.Hostname()) {
		add("url", "Square brackets must contain an IPv6 address.")
	} else if port := u.Port(); port != "" {
		n, e := strconv.Atoi(port)
		if e != nil || n < 1 || n > 65535 {
			add("url", "Port must be between 1 and 65535.")
		}
	} else if strings.HasSuffix(u.Host, ":") {
		add("url", "Enter a valid port.")
	}
	if r.Method == "" {
		r.Method = "GET"
	}
	switch r.Method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "QUERY":
	default:
		add("method", "Choose a supported method.")
	}
	if r.TimeoutSeconds == nil {
		v := 5
		r.TimeoutSeconds = &v
	}
	if *r.TimeoutSeconds < 1 || *r.TimeoutSeconds > 30 {
		add("timeoutSeconds", "Enter 1 to 30 whole seconds.")
	}
	if len(r.Body) > 64<<10 {
		add("body", "Body exceeds 64 KiB.")
	}
	if len(r.Headers) > models.MaxIPv6Headers {
		add("headers", "Use at most 32 headers.")
		return r, issues
	}

	total := 0
	for i, h := range r.Headers {
		total += len(h.Name) + len(h.Value)
		name := strings.ToLower(h.Name)
		valid := httpguts.ValidHeaderFieldName(h.Name) && !strings.HasPrefix(name, "proxy-")
		switch name {
		case "host", "connection", "keep-alive", "upgrade", "te", "trailer", "transfer-encoding", "content-length", "expect":
			valid = false
		}
		if !valid {
			add(fmt.Sprintf("headers[%d].name", i), "Invalid or reserved header name.")
		}
		if !httpguts.ValidHeaderFieldValue(h.Value) {
			add(fmt.Sprintf("headers[%d].value", i), "Invalid header value.")
		}
	}
	if total > 16<<10 {
		add("headers", "Headers exceed 16 KiB.")
	}
	return r, issues
}

func isIPv6Literal(host string) bool {
	a, err := netip.ParseAddr(host)
	return err == nil && a.Is6()
}
