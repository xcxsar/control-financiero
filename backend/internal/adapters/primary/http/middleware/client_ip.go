// Package middleware contiene los middlewares HTTP del router Chi:
// IP de cliente confiable, autenticación JWT, revocación y control por rol.
package middleware

import (
	"log"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
)

// ClientIP normaliza r.RemoteAddr con la IP real del cliente sin confiar a
// ciegas en X-Forwarded-For (evita evadir el límite de intentos de login).
func ClientIP(trusted []netip.Prefix, hops int) func(http.Handler) http.Handler {
	var warnNoProxies, warnShortXFF sync.Once
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(trusted) == 0 && hops == 0 && r.Header.Get("X-Forwarded-For") != "" {
				warnNoProxies.Do(func() {
					log.Printf("aviso: llegan peticiones con X-Forwarded-For, pero TRUSTED_PROXIES y TRUSTED_PROXY_HOPS están vacías: se usa %s", r.RemoteAddr)
				})
			}
			var ip netip.Addr
			var ok bool
			if hops > 0 {
				var fromXFF bool
				ip, ok, fromXFF = clientIPByHops(r, hops)
				if ok && !fromXFF {
					warnShortXFF.Do(func() {
						log.Printf("aviso: TRUSTED_PROXY_HOPS=%d, pero X-Forwarded-For no tiene una IP válida en esa posición: se usa %s", hops, r.RemoteAddr)
					})
				}
			} else {
				ip, ok = clientIP(r, trusted)
			}
			if ok {
				r.RemoteAddr = ip.String()
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIPByHops(r *http.Request, hops int) (ip netip.Addr, ok, fromXFF bool) {
	remote, ok := parseIP(r.RemoteAddr)
	if !ok {
		return netip.Addr{}, false, false
	}
	var entries []string
	for _, v := range r.Header.Values("X-Forwarded-For") {
		entries = append(entries, strings.Split(v, ",")...)
	}
	if len(entries) < hops {
		return remote, true, false
	}
	hop, ok := parseIP(strings.TrimSpace(entries[len(entries)-hops]))
	if !ok {
		return remote, true, false
	}
	return hop, true, true
}

func clientIP(r *http.Request, trusted []netip.Prefix) (netip.Addr, bool) {
	remote, ok := parseIP(r.RemoteAddr)
	if !ok {
		return netip.Addr{}, false
	}
	if !isTrusted(remote, trusted) {
		return remote, true
	}
	client := remote
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		hop, ok := parseIP(strings.TrimSpace(hops[i]))
		if !ok {
			break
		}
		client = hop
		if !isTrusted(hop, trusted) {
			break
		}
	}
	return client, true
}

func parseIP(s string) (netip.Addr, bool) {
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap().WithZone(""), true
}

func isTrusted(addr netip.Addr, trusted []netip.Prefix) bool {
	for _, p := range trusted {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}
