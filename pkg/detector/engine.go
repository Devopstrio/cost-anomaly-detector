package detector

import (
	"math"
)

// AnomalyResult holds statistical anomaly evaluation details
type AnomalyResult struct {
	ResourceID   string  `json:"resource_id"`
	CurrentCost  float64 `json:"current_cost"`
	BaselineCost float64 `json:"baseline_cost"`
	SpikeRatio   float64 `json:"spike_ratio"`
	IsAnomaly    bool    `json:"is_anomaly"`
}

// DetectorEngine computes statistical anomalies on cloud spend
type DetectorEngine struct {
	thresholdMultiplier float64
}

// NewDetectorEngine initializes a new DetectorEngine
func NewDetectorEngine(thresholdMultiplier float64) *DetectorEngine {
	if thresholdMultiplier <= 0 {
		thresholdMultiplier = 1.35 // 35% default spike threshold
	}
	return &DetectorEngine{thresholdMultiplier: thresholdMultiplier}
}

// EvaluateSpike analyzes current vs baseline cloud cost
func (de *DetectorEngine) EvaluateSpike(resourceID string, currentCost, baselineCost float64) AnomalyResult {
	if baselineCost <= 0 {
		return AnomalyResult{
			ResourceID:   resourceID,
			CurrentCost:  currentCost,
			BaselineCost: baselineCost,
			SpikeRatio:   0,
			IsAnomaly:    false,
		}
	}

	ratio := currentCost / baselineCost
	isAnomaly := ratio >= de.thresholdMultiplier

	return AnomalyResult{
		ResourceID:   resourceID,
		CurrentCost:  currentCost,
		BaselineCost: baselineCost,
		SpikeRatio:   math.Round(ratio*100) / 100,
		IsAnomaly:    isAnomaly,
	}
}
