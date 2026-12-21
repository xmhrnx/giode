package router

import (
	"net/url"
	"strings"
)

func flatten(prefix string, routes []Route) []Route {
	var out []Route
	for _, rt := range routes {
		if prefix != "" {
			rt.Path = strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(rt.Path, "/")
		}
		if rt.View != nil || len(rt.Children) == 0 {
			out = append(out, rt)
		}
		out = append(out, flatten(rt.Path, rt.Children)...)
	}
	return out
}

// Guard runs before navigation, including deep links and Back.
func (r *Router) Guard(fn func(from, to string) bool) *Router { r.guard = fn; return r }

// Local disables browser URL integration for an embedded router.
func (r *Router) Local(local bool) *Router { r.local = local; return r }
func (r *Router) allowed(path string) bool {
	return r.path != path && (r.guard == nil || r.guard(r.path, path))
}
func (r *Router) write(mode string) {
	if !r.local && r.syncPath != nil {
		r.syncPath(mode)
	}
}

// Param returns a decoded path parameter from the current route.
func (r *Router) Param(name string) string { _, p, _ := r.match(r.path); return p[name] }

// Query returns the current URL query values.
func (r *Router) Query() url.Values {
	_, q, _ := strings.Cut(r.path, "?")
	v, _ := url.ParseQuery(q)
	return v
}

func (r *Router) match(path string) (View, map[string]string, bool) {
	path, _, _ = strings.Cut(path, "?")
	for _, rt := range r.routes {
		if rt.Path == path {
			return rt.View, nil, true
		}
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
routes:
	for _, rt := range r.routes {
		pat := strings.Split(strings.Trim(rt.Path, "/"), "/")
		params := map[string]string{}
		for i, k := range pat {
			if strings.HasPrefix(k, "*") && i == len(pat)-1 && i <= len(parts) {
				val, err := url.PathUnescape(strings.Join(parts[i:], "/"))
				if err != nil {
					continue routes
				}
				params[k[1:]] = val
				return rt.View, params, true
			}
			if i >= len(parts) {
				continue routes
			}
			switch {
			case strings.HasPrefix(k, ":"):
				k = k[1:]
			case strings.HasPrefix(k, "{") && strings.HasSuffix(k, "}"):
				k = k[1 : len(k)-1]
			case parts[i] == k:
				continue
			default:
				continue routes
			}
			val, err := url.PathUnescape(parts[i])
			if err != nil || val == "" {
				continue routes
			}
			params[k] = val
		}
		if len(pat) == len(parts) {
			return rt.View, params, true
		}
	}
	return nil, nil, false
}
