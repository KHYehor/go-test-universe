package metrics

import (
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
)

func RegisterMetricsRouter(mux *http.ServeMux) {
	mux.Handle("/metrics", promhttp.Handler())
}
