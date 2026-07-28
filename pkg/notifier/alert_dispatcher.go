package notifier

import (
	"fmt"
	"github.com/Devopstrio/cost-anomaly-detector/pkg/detector"
)

// AlertDispatcher handles dispatching cost anomaly notifications
type AlertDispatcher struct {
	webhookURL string
}

// NewAlertDispatcher initializes an AlertDispatcher
func NewAlertDispatcher(webhookURL string) *AlertDispatcher {
	return &AlertDispatcher{webhookURL: webhookURL}
}

// FormatAlert Message creates human-readable alert output
func (ad *AlertDispatcher) FormatAlert(res detector.AnomalyResult) string {
	if !res.IsAnomaly {
		return fmt.Sprintf("[INFO] Resource %s spend is within baseline limits ($%.2f)", res.ResourceID, res.CurrentCost)
	}
	return fmt.Sprintf("[ALERT] Cost Spike Detected on %s! Current: $%.2f vs Baseline: $%.2f (Spike: %.2fx)",
		res.ResourceID, res.CurrentCost, res.BaselineCost, res.SpikeRatio)
}
