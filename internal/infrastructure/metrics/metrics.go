package metrics

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	ticketsVeryImportantCounterTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace:   "tickets",
		Subsystem:   "",
		Name:        "very_important_counter_total",
		Help:        "Total number of very important things processed",
		ConstLabels: nil,
	})

	messagesProcessedTotalCounter = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace:   "messages",
		Subsystem:   "",
		Name:        "processed_total",
		Help:        "The total number of processed messages",
		ConstLabels: nil,
	}, []string{"topic", "handler"})

	messagesProcessingFailedTotalCounter = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace:   "messages",
		Subsystem:   "",
		Name:        "processing_failed_total",
		Help:        "The total number of message processing failures",
		ConstLabels: nil,
	}, []string{"topic", "handler"})

	messagesProcessingDurationSecondsSummary = promauto.NewSummaryVec(prometheus.SummaryOpts{
		Namespace:   "messages",
		Subsystem:   "",
		Name:        "processing_duration_seconds",
		Help:        "The total time spent processing messages",
		ConstLabels: nil,
		Objectives:  map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
		MaxAge:      0,
		AgeBuckets:  0,
		BufCap:      0,
	}, []string{"topic", "handler"})
)

func Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			ticketsVeryImportantCounterTotal.Inc()
		}
	}
}
