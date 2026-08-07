package middlewares

import (
	"strconv"
	"time"

	metrics "github.com/aruncs31s/gometrics/metrics/http"

	"github.com/gin-gonic/gin"
)

func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		metrics.ActiveRequests.Inc()
		defer metrics.ActiveRequests.Dec()

		start := time.Now()

		c.Next()

		status := strconv.Itoa(c.Writer.Status())
		path := c.FullPath()

		if path == "" {
			path = c.Request.URL.Path
		}

		metrics.RequestCount.WithLabelValues(
			c.Request.Method,
			path,
			status,
		).Inc()

		metrics.RequestDuration.WithLabelValues(
			c.Request.Method,
			path,
		).Observe(time.Since(start).Seconds())
	}
}
