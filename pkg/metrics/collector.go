package metrics

import (
	"sync"
)

// MetricDataPoint represents a cloud resource billing data point
type MetricDataPoint struct {
	ResourceID string  `json:"resource_id"`
	Service    string  `json:"service"`
	Provider   string  `json:"provider"`
	CostUSD    float64 `json:"cost_usd"`
}

// Collector stores and buffers cloud billing metrics in memory
type Collector struct {
	mu      sync.RWMutex
	metrics []MetricDataPoint
}

// NewCollector initializes a new metric Collector
func NewCollector() *Collector {
	return &Collector{
		metrics: make([]MetricDataPoint, 0),
	}
}

// RecordMetric appends a new billing data point
func (c *Collector) RecordMetric(dp MetricDataPoint) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.metrics = append(c.metrics, dp)
}

// GetMetrics returns all recorded metric data points
func (c *Collector) GetMetrics() []MetricDataPoint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	copied := make([]MetricDataPoint, len(c.metrics))
	copy(copied, c.metrics)
	return copied
}
