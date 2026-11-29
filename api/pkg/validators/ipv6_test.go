package validators

import (
	"strings"
	"testing"

	"github.com/NdoleStudio/httpmock/pkg/models"
)

func TestIPv6URLAuthority(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"example.org/https://upstream.example/path", "https://example.org/https://upstream.example/path"},
		{"[2606:4700::abcd]:8080/path", "https://[2606:4700::abcd]:8080/path"},
		{"ftp://example.org/path", ""},
		{"https://2606:4700::abcd:8080/path", ""},
	} {
		r, issues := ValidateIPv6Request(models.IPv6Request{URL: tc.input})
		if tc.want != "" {
			if r.URL != tc.want || len(issues) != 0 {
				t.Errorf("%s: %s %v", tc.input, r.URL, issues)
			}
			continue
		}
		if len(issues) != 1 || issues[0].Field != "url" || (strings.Contains(tc.input, "::") && !strings.Contains(issues[0].Message, "brackets")) {
			t.Errorf("%s: %v", tc.input, issues)
		}
	}
}

func TestValidateIPv6Request(t *testing.T) {
	r, issues := ValidateIPv6Request(models.IPv6Request{URL: "example.org:8443/path?q=a"})
	if len(issues) != 0 || r.URL != "https://example.org:8443/path?q=a" || r.Method != "GET" || *r.TimeoutSeconds != 5 {
		t.Fatal(r, issues)
	}

	r.Headers = []models.HeaderPair{{Name: "Example", Value: "ok"}, {Name: "Host", Value: "elsewhere"}}
	_, issues = ValidateIPv6Request(r)
	if len(issues) != 1 || issues[0].Field != "headers[1].name" {
		t.Fatal(issues)
	}
}

func TestIPv6QueryWithBody(t *testing.T) {
	input := models.IPv6Request{URL: "https://example.org/search", Method: "QUERY", Body: `{"name":"example"}`}
	r, issues := ValidateIPv6Request(input)
	if len(issues) != 0 || r.Method != input.Method || r.Body != input.Body {
		t.Fatal(r, issues)
	}
}
