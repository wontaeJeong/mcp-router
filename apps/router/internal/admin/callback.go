package admin

import (
	"net"
	"net/http"
	"net/netip"
	"net/url"
)

func callbackMatches(request *http.Request, configured string, trustedProxyCIDRs []netip.Prefix) bool {
	target, err := url.Parse(configured)
	if err != nil || request.Host != target.Host || request.URL.Path != target.Path {
		return false
	}
	return callbackScheme(request, trustedProxyCIDRs) == target.Scheme
}

func callbackScheme(request *http.Request, trustedProxyCIDRs []netip.Prefix) string {
	if trustedProxy(request.RemoteAddr, trustedProxyCIDRs) {
		values := request.Header.Values("X-Forwarded-Proto")
		if len(values) != 1 || (values[0] != "http" && values[0] != "https") {
			return ""
		}
		return values[0]
	}
	if request.TLS != nil {
		return "https"
	}
	return "http"
}

func trustedProxy(remoteAddress string, trustedProxyCIDRs []netip.Prefix) bool {
	host, _, err := net.SplitHostPort(remoteAddress)
	if err != nil {
		return false
	}
	address, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	address = address.Unmap()
	for _, prefix := range trustedProxyCIDRs {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}
