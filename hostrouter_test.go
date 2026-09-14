package hostrouter

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func handlerOK(body string) chi.Router {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, body)
	})
	return r
}

func serve(t *testing.T, hr Routes, host string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
	req.Host = host
	hr.ServeHTTP(rec, req)
	return rec
}

func TestMapEmptyDefault(t *testing.T) {
	hr := New()
	hr.Map("", handlerOK("default"))

	rec := serve(t, hr, "example.com")
	if rec.Code != 200 || rec.Body.String() != "default" {
		t.Fatalf("Map(\"\") should serve unmatched hosts; code=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestMapEmptyDefaultDoesNotOverrideExact(t *testing.T) {
	hr := New()
	hr.Map("", handlerOK("default"))
	hr.Map("api.example.com", handlerOK("api"))

	rec := serve(t, hr, "api.example.com")
	if rec.Code != 200 || rec.Body.String() != "api" {
		t.Fatalf("exact host should win; code=%d body=%q", rec.Code, rec.Body.String())
	}

	rec = serve(t, hr, "other.example.com")
	if rec.Code != 200 || rec.Body.String() != "default" {
		t.Fatalf("unmatched should hit Map(\"\"); code=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestMapStarStillCatchAll(t *testing.T) {
	hr := New()
	hr.Map("*", handlerOK("star"))

	rec := serve(t, hr, "anything.example.com")
	if rec.Code != 200 || rec.Body.String() != "star" {
		t.Fatalf("Map(\"*\") catch-all; code=%d body=%q", rec.Code, rec.Body.String())
	}
}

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
