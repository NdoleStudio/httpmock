package validators

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/NdoleStudio/httpmock/pkg/models"
	"golang.org/x/net/http/httpguts"
)

func ValidateIPv6Request(r models.IPv6Request) (models.IPv6Request, []models.FieldError) {
	var issues []models.FieldError
	add := func(field, message string) {
		issues = append(issues, models.FieldError{Field: field, Message: message})
	}
	r.URL = strings.TrimSpace(r.URL)
	if !strings.HasPrefix(strings.ToLower(r.URL), "https://") && !strings.HasPrefix(strings.ToLower(r.URL), "http://") && !strings.Contains(strings.SplitN(r.URL, "?", 2)[0], "://") {
		r.URL = "https://" + r.URL
	}
	u, err := url.ParseRequestURI(r.URL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(u.Host, "%\\") || strings.Contains(r.URL, "#") {
		add("url", "Enter a public HTTP or HTTPS URL without credentials or a fragment.")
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
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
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
