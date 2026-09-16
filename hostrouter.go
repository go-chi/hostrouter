package hostrouter

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Routes map[string]chi.Router

var _ chi.Routes = Routes{}

func New() Routes {
	return Routes{}
}

func (hr Routes) Match(rctx *chi.Context, method, path string) bool {
	return true
}

func (hr Routes) Find(rctx *chi.Context, method, path string) string {
	return ""
}

func (hr Routes) Map(host string, h chi.Router) {
	hr[strings.ToLower(host)] = h
}

func (hr Routes) Unmap(host string) {
	delete(hr, strings.ToLower(host))
}

func (hr Routes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(requestHost(r))
	if router, ok := hr[host]; ok {
		router.ServeHTTP(w, r)
		return
	}
	if router, ok := hr[strings.ToLower(getWildcardHost(host))]; ok {
		router.ServeHTTP(w, r)
		return
	}
	// Match mapped patterns with '*' in any label, e.g. api.*.example.com.
	for pattern, router := range hr {
		if pattern == "*" {
			continue
		}
		if hostMatchesPattern(pattern, host) {
			router.ServeHTTP(w, r)
			return
		}
	}
	if router, ok := hr["*"]; ok {
		router.ServeHTTP(w, r)
		return
	}
	http.Error(w, http.StatusText(404), 404)
}

func (hr Routes) Routes() []chi.Route {
	return hr[""].Routes()
}

func (hr Routes) Middlewares() chi.Middlewares {
	return chi.Middlewares{}
}

func requestHost(r *http.Request) (host string) {
	// not standard, but most popular
	host = r.Header.Get("X-Forwarded-Host")
	if host != "" {
		return
	}

	// RFC 7239
	host = r.Header.Get("Forwarded")
	_, _, host = parseForwarded(host)
	if host != "" {
		return
	}

	// if all else fails fall back to request host
	host = r.Host
	return
}

func parseForwarded(forwarded string) (addr, proto, host string) {
	if forwarded == "" {
		return
	}
	for _, forwardedPair := range strings.Split(forwarded, ";") {
		if tv := strings.SplitN(forwardedPair, "=", 2); len(tv) == 2 {
			token, value := tv[0], tv[1]
			token = strings.TrimSpace(token)
			value = strings.TrimSpace(strings.Trim(value, `"`))
			switch strings.ToLower(token) {
			case "for":
				addr = value
			case "proto":
				proto = value
			case "host":
				host = value
			}

		}
	}
	return
}

func getWildcardHost(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) > 1 {
		wildcard := append([]string{"*"}, parts[1:]...)
		return strings.Join(wildcard, ".")
	}
	return strings.Join(parts, ".")
}

// hostMatchesPattern reports whether host matches a Map() pattern whose
// labels are either exact or '*'. Label counts must be equal, so
// "api.*.example.com" matches "api.foo.example.com" but not
// "api.foo.bar.example.com".
func hostMatchesPattern(pattern, host string) bool {
	if pattern == "" || pattern == "*" || pattern == host {
		return false
	}
	pp := strings.Split(pattern, ".")
	hp := strings.Split(host, ".")
	if len(pp) != len(hp) {
		return false
	}
	star := false
	for i := range pp {
		if pp[i] == "*" {
			star = true
			continue
		}
		if pp[i] != hp[i] {
			return false
		}
	}
	return star
}
