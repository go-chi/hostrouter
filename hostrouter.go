package hostrouter

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Routes struct {
	hosts    map[string]chi.Router
	notFound http.HandlerFunc
}

var _ chi.Routes = (*Routes)(nil)

func New() *Routes {
	return &Routes{hosts: make(map[string]chi.Router)}
}

func (hr *Routes) Match(rctx *chi.Context, method, path string) bool {
	return true
}

func (hr *Routes) Find(rctx *chi.Context, method, path string) string {
	return ""
}

func (hr *Routes) Map(host string, h chi.Router) {
	if hr.hosts == nil {
		hr.hosts = make(map[string]chi.Router)
	}
	hr.hosts[strings.ToLower(host)] = h
}

func (hr *Routes) Unmap(host string) {
	if hr.hosts == nil {
		return
	}
	delete(hr.hosts, strings.ToLower(host))
}

// NotFound sets a custom handler for requests whose Host matches no Map entry
// (including "*" and wildcard hosts). Follows chi's NotFound hook.
func (hr *Routes) NotFound(handlerFn http.HandlerFunc) {
	hr.notFound = handlerFn
}

func (hr *Routes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if router := hr.routerFor(requestHost(r)); router != nil {
		router.ServeHTTP(w, r)
		return
	}
	if hr != nil && hr.notFound != nil {
		hr.notFound(w, r)
		return
	}
	http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
}

func (hr *Routes) routerFor(host string) chi.Router {
	if hr == nil || hr.hosts == nil {
		return nil
	}
	host = strings.ToLower(host)
	if router, ok := hr.hosts[host]; ok {
		return router
	}
	if router, ok := hr.hosts[strings.ToLower(getWildcardHost(host))]; ok {
		return router
	}
	if router, ok := hr.hosts["*"]; ok {
		return router
	}
	return nil
}

func (hr *Routes) Routes() []chi.Route {
	if hr == nil || hr.hosts == nil {
		return nil
	}
	r := hr.hosts[""]
	if r == nil {
		return nil
	}
	return r.Routes()
}

func (hr *Routes) Middlewares() chi.Middlewares {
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
