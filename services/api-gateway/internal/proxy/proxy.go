package proxy

import (
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// NewReverseProxy creates a reverse proxy that forwards to target while
// preserving request IDs and returning JSON on upstream failures.
func NewReverseProxy(target string) http.Handler {
	upstream, err := url.Parse(target)
	if err != nil {
		panic(err)
	}

	p := httputil.NewSingleHostReverseProxy(upstream)
	director := p.Director

	p.Director = func(req *http.Request) {
		requestID := chimiddleware.GetReqID(req.Context())
		director(req)
		req.Host = upstream.Host
		req.Header.Set("X-Forwarded-Host", upstream.Host)
		if requestID != "" {
			req.Header.Set("X-Request-ID", requestID)
		}
	}

	p.Transport = &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}

	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "upstream service unavailable",
		})
	}

	return p
}
