// internal/http/middleware/prometheus.go
package middleware

import (
	"time"

	"github.com/GEtBUsyliVn/booking/internal/metrics"
	"github.com/gin-gonic/gin"
)

func Prometheus(m *metrics.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		method := c.Request.Method
		endpoint := c.FullPath()
		if endpoint == "" {
			endpoint = "unknown"
		}

		m.HTTPRequestsActive.WithLabelValues(method, endpoint).Inc()
		defer m.HTTPRequestsActive.WithLabelValues(method, endpoint).Dec()

		c.Next()

		status := c.Writer.Status()
		m.HTTPRequestsTotal.WithLabelValues(method, endpoint, metrics.StatusCodeLabel(status)).Inc()
		m.HTTPRequestDuration.WithLabelValues(method, endpoint).Observe(metrics.NowSeconds(start))
	}
}
