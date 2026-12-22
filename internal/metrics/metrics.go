package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

const (
	metricControllerLabel = "controller"
	metricControllerValue = "wan_ip_annotator"
	metricNamespace       = "wan_ip_annotator"
	fritzSOAPClient       = "fritz_soap_requests"
)

var (
	// TotalFritzBoxCalls is a Prometheus counter that tracks the total number of FritzBox SOAP calls
	TotalFritzBoxCalls = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: metricNamespace,
			Subsystem: fritzSOAPClient,
			Name:      "total",
			Help:      "Total number of FritzBox SOAP calls",
			ConstLabels: prometheus.Labels{
				metricControllerLabel: metricControllerValue,
			},
		}, []string{"method"})

	// FritzBoxCallErrors is a Prometheus counter that tracks the number of FritzBox SOAP  calls that failed
	FritzBoxCallErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: metricNamespace,
			Subsystem: fritzSOAPClient,
			Name:      "errors_total",
			Help:      "Number of FritzBox SOAP calls that failed",
			ConstLabels: prometheus.Labels{
				metricControllerLabel: metricControllerValue,
			},
		}, []string{"method"})
)

func init() {
	metrics.Registry.MustRegister(TotalFritzBoxCalls)
	metrics.Registry.MustRegister(FritzBoxCallErrors)
}
