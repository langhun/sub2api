// Package httpsurface owns the site's HTTP presentation policy. Gateway
// authentication and protocol error writers remain with the upstream router.
package httpsurface

import (
	"net/http"
	"strings"
)

const daiGuaLogoPath = "/custom/brand-identity/logo.svg"

// Only known UI routes are canonicalized. Never lowercase API paths, assets,
// or dynamic identifiers: those may be case sensitive.
var pages = strings.Fields(`
	/ /setup /home /login /register /email-verify /forgot-password /reset-password
	/auth/callback /auth/oauth/callback /auth/linuxdo/callback /auth/wechat/callback /auth/wechat/payment/callback
	/auth/dingtalk/callback /auth/dingtalk/email-completion /auth/oidc/callback
	/model-plaza /key-usage /dashboard /keys /batch-image /docs/batch-image /usage /redeem /affiliate
	/available-channels /profile /subscriptions /purchase /orders
	/payment/qrcode /payment/result /payment/stripe /payment/airwallex /payment/stripe-popup
	/admin /admin/dashboard /admin/ops /admin/audit-logs /admin/users /admin/groups
	/admin/channels /admin/channels/pricing /admin/channels/monitor /monitor
	/admin/subscriptions /admin/accounts /admin/plugins /admin/announcements /admin/proxies
	/admin/redeem /admin/promo-codes /admin/settings /admin/risk-control
	/admin/registration-risk /admin/prompt-audit /admin/usage
	/admin/affiliates /admin/affiliates/invites /admin/affiliates/rebates /admin/affiliates/transfers
	/admin/orders/dashboard /admin/orders /admin/orders/plans
	/dino /pixel /checkin /leaderboard /redpacket /docs /game-hall /tickets /admin/support/tickets
`)

var parameterPrefixes = []string{"/legal/", "/custom/", "/docs/", "/tickets/", "/admin/support/tickets/"}

func canonicalPage(path string) string {
	trimmed := strings.TrimRight(path, "/")
	lower := strings.ToLower(trimmed)
	for _, page := range pages {
		if lower == page {
			return page
		}
	}
	for _, prefix := range parameterPrefixes {
		if strings.HasPrefix(lower, prefix) {
			parameter := trimmed[len(prefix):]
			if parameter != "" && !strings.ContainsAny(parameter, "/\\") {
				return prefix + parameter
			}
		}
	}
	return ""
}

// Wrap is an outer HTTP adapter so path and HEAD handling occur before Gin
// selects a route and before the embedded frontend can serve its SPA fallback.
func Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		// Escaped separators and backslashes are never treated as UI addresses.
		// Redirect using a relative URL object to retain query encoding safely.
		if r.URL.RawPath == "" && !strings.Contains(r.URL.Path, "\\") {
			if path := canonicalPage(r.URL.Path); path != "" && path != r.URL.Path {
				target := *r.URL
				target.Path = path
				target.RawPath = ""
				target.Scheme, target.Host = "", ""
				http.Redirect(w, r, target.String(), http.StatusMovedPermanently)
				return
			}
		}
		originalWriter := w
		if r.Method == http.MethodHead {
			w = &headWriter{ResponseWriter: w}
		}
		switch r.URL.Path {
		case "/logo.svg", "/favicon.ico":
			target := *r.URL
			target.Path = daiGuaLogoPath
			target.RawPath = ""
			w.Header().Set("Location", target.String())
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusFound)
			return
		case "/robots.txt":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Cache-Control", "public, max-age=300")
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /api/\nDisallow: /v1/\nDisallow: /v1beta/\nDisallow: /admin\nDisallow: /auth/\nDisallow: /login\nDisallow: /register\nDisallow: /reset-password\nDisallow: /forgot-password\n"))
			return
		case "/sitemap.xml":
			// No sitemap is published. Return an honest resource error instead
			// of a 200 SPA document that later renders a client-side 404 page.
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><error><code>NOT_FOUND</code></error>`))
			return
		}
		if r.Method == http.MethodHead && (r.URL.Path == "/health" || r.URL.Path == "/v1/models" || r.URL.Path == "/v1/models/") {
			clone := r.Clone(r.Context())
			clone.Method = http.MethodGet
			next.ServeHTTP(w, clone)
			return
		}
		next.ServeHTTP(originalWriter, r)
	})
}

type headWriter struct {
	http.ResponseWriter
	wroteHeader bool
}

func (w *headWriter) WriteHeader(status int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *headWriter) Write(body []byte) (int, error) {
	// Commit the status and headers even when the GET handler only calls Write.
	w.WriteHeader(http.StatusOK)
	return len(body), nil
}
