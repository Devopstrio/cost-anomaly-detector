package metrics

import (
	"testing"
)

func TestRecordAndGetMetrics(t *testing.T) {
	c := NewCollector()
	c.RecordMetric(MetricDataPoint{
		ResourceID: "db-master-01",
		Service:    "RDS",
		Provider:   "AWS",
		CostUSD:    1200.50,
	})

	metrics := c.GetMetrics()
	if len(metrics) != 1 {
		t.Fatalf("expected 1 metric point, got %d", len(metrics))
	}

	if metrics[0].Service != "RDS" {
		t.Errorf("expected service RDS, got %s", metrics[0].Service)
	}
}
