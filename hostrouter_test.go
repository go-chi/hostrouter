package hostrouter

import (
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

func requestHostHeader(host string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = host
	return req
}

func TestNotFoundDefault(t *testing.T) {
	hr := New()
	rec := httptest.NewRecorder()
	hr.ServeHTTP(rec, requestHostHeader("unknown.example"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestNotFoundCustom(t *testing.T) {
	hr := New()
	hr.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		w.Write([]byte("unknown host"))
	})
	rec := httptest.NewRecorder()
	hr.ServeHTTP(rec, requestHostHeader("unknown.example"))
	if rec.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want 418", rec.Code)
	}
	if rec.Body.String() != "unknown host" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestNotFoundDoesNotOverrideMappedHost(t *testing.T) {
	hr := New()
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	hr.Map("api.example.com", r)
	hr.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	})
	rec := httptest.NewRecorder()
	hr.ServeHTTP(rec, requestHostHeader("api.example.com"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestStarCatchAllBeatsNotFound(t *testing.T) {
	hr := New()
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("star"))
	})
	hr.Map("*", r)
	hr.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("nf"))
	})
	rec := httptest.NewRecorder()
	hr.ServeHTTP(rec, requestHostHeader("whatever.example"))
	if rec.Body.String() != "star" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}
