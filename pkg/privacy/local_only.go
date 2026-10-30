// Package privacy contains the protections used by this local Mac installation.
package privacy

import (
	"context"
	_ "embed"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed content_security_policy.txt
var contentSecurityPolicy string

var ErrOutboundDisabled = errors.New("outbound HTTP is disabled in local_only mode")

// DisableOutboundHTTP runs before any clients are initialized. Keep the concrete
// transport type because the application's clients clone http.DefaultTransport.
// Reject before DNS lookup, including TLS, redirects and configured proxies.
func DisableOutboundHTTP() {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	denyDial := func(context.Context, string, string) (net.Conn, error) {
		return nil, ErrOutboundDisabled
	}
	transport.DialContext = denyDial
	transport.DialTLSContext = denyDial
	transport.Dial = nil
	transport.DialTLS = nil
	http.DefaultTransport = transport
	http.DefaultClient.Transport = transport
}

func localHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// LocalOnlyMiddleware also rejects foreign Host/Origin values so that a web
// page cannot reach the local API through DNS rebinding or a cross-site form.
func LocalOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		host := c.Request.Host
		if parsed, _, err := net.SplitHostPort(host); err == nil {
			host = parsed
		}
		if !localHost(host) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || u.Scheme != "http" || !localHost(u.Hostname()) {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
		}
		c.Header("Content-Security-Policy", strings.TrimSpace(contentSecurityPolicy))
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Permissions-Policy", "geolocation=(), camera=(), microphone=()")
		c.Header("X-DNS-Prefetch-Control", "off")
		c.Next()
	}
}
