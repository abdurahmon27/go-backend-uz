package main

import (
	"os"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
)

func main() {
	h := prometheus.NewHistogram(prometheus.HistogramOpts{Name: "latency_seconds", Help: "Sinov latency.", Buckets: []float64{0.1, 0.3, 1}})
	for _, v := range []float64{0.05, 0.09, 0.2, 0.7} {
		h.Observe(v)
	}
	r := prometheus.NewRegistry()
	r.MustRegister(h)
	families, err := r.Gather()
	if err != nil {
		panic(err)
	}
	for _, f := range families {
		if _, err := expfmt.MetricFamilyToText(os.Stdout, f); err != nil {
			panic(err)
		}
	}
}
