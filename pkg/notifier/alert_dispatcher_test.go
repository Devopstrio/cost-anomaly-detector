package notifier

import (
	"strings"
	"testing"

	"github.com/Devopstrio/cost-anomaly-detector/pkg/detector"
)

func TestFormatAlertSpike(t *testing.T) {
	dispatcher := NewAlertDispatcher("https://hooks.slack.com/services/test")
	res := detector.AnomalyResult{
		ResourceID:   "vol-0991",
		CurrentCost:  3000.0,
		BaselineCost: 1000.0,
		SpikeRatio:   3.0,
		IsAnomaly:    true,
	}

	msg := dispatcher.FormatAlert(res)
	if !strings.Contains(msg, "[ALERT]") || !strings.Contains(msg, "vol-0991") {
		t.Errorf("unexpected formatted alert message: %s", msg)
	}
}
