package receive

import (
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// near reports whether a name can only mean this machine or a private network, or is one we were given.
// Any other name can be bought and pointed here by a stranger's website.
func (s *Server) near(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if slices.Contains(s.hosts, host) {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
	}
	if host != "" && !strings.Contains(host, ".") {
		return true // such as localhost, or a container's name
	}
	return slices.ContainsFunc([]string{".localhost", ".local", ".internal", ".test"}, func(end string) bool { return strings.HasSuffix(host, end) })
}

// nearby keeps strangers' websites away from the practice records, and from any system behind this one.
// Software in a browser is let in when its own address is near.
func (s *Server) nearby(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = strings.Trim(r.Host, "[]")
		}
		// Any IP address will do here: a website cannot take one over the way it can a name.
		if net.ParseIP(host) == nil && !s.near(host) {
			refuse(w, http.StatusForbidden, "forbidden", "This practice server does not know that name. Use its IP address, or start it with --page-host and the name.")
			return
		}
		if from := r.Header.Get("Origin"); from != "" {
			u, err := url.Parse(from)
			if err != nil || !s.near(u.Hostname()) {
				refuse(w, http.StatusForbidden, "forbidden", "Only software on this machine or your private network may use this from a browser. For another address, start it with --page-host and the name.")
				return
			}
			if h := w.Header(); s.front == nil { // a system behind this one gives its own permission
				h.Set("Access-Control-Allow-Origin", from)
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Prefer, If-None-Exist, If-Match, X-Request-ID")
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
				h.Set("Access-Control-Expose-Headers", "Location, ETag, Retry-After")
				h.Set("Vary", "Origin")
			}
		}
		next.ServeHTTP(w, r)
	})
}
