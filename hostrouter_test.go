package hostrouter

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func Test_getWildcardHost(t *testing.T) {
	type args struct {
		host string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"no wildcard in 1-part host", args{"com"}, "com"},
		{"wildcard in 2-part", args{"dot.com"}, "*.com"},
		{"wildcard in 3-part", args{"amazing.dot.com"}, "*.dot.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getWildcardHost(tt.args.host); got != tt.want {
				t.Errorf("getWildcardHost() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_hostMatchesPattern(t *testing.T) {
	tests := []struct {
		pattern, host string
		want          bool
	}{
		{"api.*.example.com", "api.foo.example.com", true},
		{"api.*.example.com", "api.bar.example.com", true},
		{"api.*.example.com", "api.foo.bar.example.com", false},
		{"api.*.example.com", "other.foo.example.com", false},
		{"*.example.com", "foo.example.com", true},
		{"*.example.com", "foo.bar.example.com", false},
		{"exact.example.com", "exact.example.com", false}, // exact handled separately
		{"*", "anything.com", false},
		{"api.*.example.com", "api.foo.example.net", false},
	}
	for _, tt := range tests {
		t.Run(tt.pattern+"/"+tt.host, func(t *testing.T) {
			if got := hostMatchesPattern(tt.pattern, tt.host); got != tt.want {
				t.Errorf("hostMatchesPattern(%q, %q) = %v, want %v", tt.pattern, tt.host, got, tt.want)
			}
		})
	}
}

func namedRouter(name string) chi.Router {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, name)
	})
	return r
}

func TestServeHTTP_middleWildcard(t *testing.T) {
	hr := New()
	hr.Map("api.*.example.com", namedRouter("api-wild"))
	hr.Map("*.example.com", namedRouter("first-wild"))
	hr.Map("exact.example.com", namedRouter("exact"))
	hr.Map("*", namedRouter("star"))

	hit := func(host string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
		req.Host = host
		rr := httptest.NewRecorder()
		hr.ServeHTTP(rr, req)
		return rr.Code, rr.Body.String()
	}

	if code, body := hit("exact.example.com"); code != 200 || body != "exact" {
		t.Fatalf("exact: got %d %q", code, body)
	}
	if code, body := hit("foo.example.com"); code != 200 || body != "first-wild" {
		t.Fatalf("first-label wildcard: got %d %q", code, body)
	}
	if code, body := hit("api.foo.example.com"); code != 200 || body != "api-wild" {
		t.Fatalf("middle wildcard: got %d %q", code, body)
	}
	if code, body := hit("other.example.net"); code != 200 || body != "star" {
		t.Fatalf("catch-all: got %d %q", code, body)
	}
}

func TestServeHTTP_middleWildcardNoCatchAll(t *testing.T) {
	hr := New()
	hr.Map("api.*.example.com", namedRouter("api-wild"))

	req := httptest.NewRequest(http.MethodGet, "http://api.foo.bar.example.com/", nil)
	req.Host = "api.foo.bar.example.com"
	rr := httptest.NewRecorder()
	hr.ServeHTTP(rr, req)
	if rr.Code != 404 {
		t.Fatalf("extra labels should 404, got %d %q", rr.Code, rr.Body.String())
	}
}
