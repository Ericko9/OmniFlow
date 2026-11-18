// Package proxy menyediakan reverse proxy dinamis untuk meneruskan request HTTP
// dari API Gateway menuju downstream microservices OmniFlow.
package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/packages/logger"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/config"
)

// RouteTarget merepresentasikan pemetaan prefix path ke satu microservice downstream.
type RouteTarget struct {
	Name       string
	PathPrefix string
	TargetURL  *url.URL
	Proxy      *httputil.ReverseProxy
}

// Router mengelola tabel routing reverse proxy di API Gateway.
type Router struct {
	routes []RouteTarget
	log    *logger.Logger
}

// NewRouter membangun instance Router dengan daftar upstream dari konfigurasi.
func NewRouter(cfg config.Config, log *logger.Logger) (*Router, error) {
	definitions := []struct {
		name   string
		prefix string
		rawURL string
	}{
		{name: "auth-service", prefix: "/api/v1/auth", rawURL: cfg.AuthServiceURL},
		{name: "inventory-service", prefix: "/api/v1/inventory", rawURL: cfg.InventoryServiceURL},
		{name: "order-service", prefix: "/api/v1/orders", rawURL: cfg.OrderServiceURL},
		{name: "payment-service", prefix: "/api/v1/payments", rawURL: cfg.PaymentServiceURL},
		{name: "analytics-service", prefix: "/api/v1/analytics", rawURL: cfg.AnalyticsServiceURL},
	}

	routes := make([]RouteTarget, 0, len(definitions))
	for _, def := range definitions {
		parsed, err := url.Parse(def.rawURL)
		if err != nil {
			return nil, fmt.Errorf("invalid upstream URL for %s (%s): %w", def.name, def.rawURL, err)
		}

		rp := httputil.NewSingleHostReverseProxy(parsed)
		originalDirector := rp.Director
		serviceName := def.name
		targetHost := parsed.Host

		rp.Director = func(req *http.Request) {
			originalHost := req.Host
			originalDirector(req)
			req.Host = targetHost
			req.Header.Set("X-Forwarded-Host", originalHost)
			req.Header.Set("X-Gateway-Proxy", "OmniFlow-Edge")
		}

		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, proxyErr error) {
			reqID := r.Header.Get("X-Request-ID")
			log.WithContext(r.Context()).Error("downstream service unreachable",
				"upstream", serviceName,
				"path", r.URL.Path,
				"error", proxyErr,
			)
			errResp := commondto.NewErrorResponse(
				commondto.ErrCodeInternalServer,
				fmt.Sprintf("Layanan downstream '%s' sedang tidak dapat dijangkau", serviceName),
				map[string]any{
					"upstream": serviceName,
					"path":     r.URL.Path,
				},
				reqID,
			)
			_ = commondto.WriteJSON(w, http.StatusBadGateway, errResp)
		}

		routes = append(routes, RouteTarget{
			Name:       def.name,
			PathPrefix: def.prefix,
			TargetURL:  parsed,
			Proxy:      rp,
		})
	}

	return &Router{
		routes: routes,
		log:    log,
	}, nil
}

// Register mendaftarkan seluruh handler prefix microservice ke dalam http.ServeMux.
func (rt *Router) Register(mux *http.ServeMux) {
	for _, route := range rt.routes {
		r := route
		// Tangani exact prefix maupun sub-path (contoh: /api/v1/orders dan /api/v1/orders/123)
		mux.HandleFunc(r.PathPrefix, func(w http.ResponseWriter, req *http.Request) {
			r.Proxy.ServeHTTP(w, req)
		})
		mux.HandleFunc(strings.TrimRight(r.PathPrefix, "/")+"/", func(w http.ResponseWriter, req *http.Request) {
			r.Proxy.ServeHTTP(w, req)
		})
	}
}

// Routes mengembalikan daftar RouteTarget yang terdaftar.
func (rt *Router) Routes() []RouteTarget {
	return rt.routes
}
