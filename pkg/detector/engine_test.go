package detector

import (
	"testing"
)

func TestEvaluateSpikeAnomaly(t *testing.T) {
	eng := NewDetectorEngine(1.30)
	res := eng.EvaluateSpike("i-00129", 1500.0, 1000.0)

	if !res.IsAnomaly {
		t.Error("expected cost spike to be flagged as anomaly")
	}

	if res.SpikeRatio != 1.5 {
		t.Errorf("expected spike ratio 1.5, got %f", res.SpikeRatio)
	}
}

func TestEvaluateSpikeNormal(t *testing.T) {
	eng := NewDetectorEngine(1.30)
	res := eng.EvaluateSpike("i-00130", 1100.0, 1000.0)

	if res.IsAnomaly {
		t.Error("expected normal spend variation to not be anomalous")
	}
}
