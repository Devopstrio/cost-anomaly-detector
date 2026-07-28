package main

import (
	"testing"

	"github.com/Devopstrio/cost-anomaly-detector/pkg/detector"
	"github.com/Devopstrio/cost-anomaly-detector/pkg/metrics"
	"github.com/Devopstrio/cost-anomaly-detector/pkg/notifier"
)

func TestFullAnomalyPipeline(t *testing.T) {
	collector := metrics.NewCollector()
	eng := detector.NewDetectorEngine(1.25)
	dispatcher := notifier.NewAlertDispatcher("https://hooks.slack.com/services/test")

	collector.RecordMetric(metrics.MetricDataPoint{
		ResourceID: "res-1",
		Service:    "S3",
		Provider:   "AWS",
		CostUSD:    1500.0,
	})

	mList := collector.GetMetrics()
	if len(mList) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(mList))
	}

	res := eng.EvaluateSpike("res-1", 1500.0, 1000.0)
	if !res.IsAnomaly {
		t.Error("expected anomaly to be detected")
	}

	msg := dispatcher.FormatAlert(res)
	if msg == "" {
		t.Error("expected non-empty alert message")
	}
}
