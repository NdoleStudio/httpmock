package validators

import (
	"testing"

	"github.com/NdoleStudio/httpmock/pkg/models"
)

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
