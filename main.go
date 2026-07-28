package main

import (
	"fmt"

	"github.com/Devopstrio/cost-anomaly-detector/pkg/detector"
	"github.com/Devopstrio/cost-anomaly-detector/pkg/metrics"
	"github.com/Devopstrio/cost-anomaly-detector/pkg/notifier"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Devopstrio Cost Anomaly Detector Engine (v1.0.0)")
	fmt.Println("==================================================")

	collector := metrics.NewCollector()
	eng := detector.NewDetectorEngine(1.30)
	dispatcher := notifier.NewAlertDispatcher("https://hooks.slack.com/services/devopstrio/finops")

	collector.RecordMetric(metrics.MetricDataPoint{
		ResourceID: "i-099238-ec2",
		Service:    "EC2",
		Provider:   "AWS",
		CostUSD:    4500.0,
	})

	fmt.Println("[1/2] Collected Cloud Billing Data Point: i-099238-ec2 ($4,500.00)")

	result := eng.EvaluateSpike("i-099238-ec2", 4500.0, 2000.0)
	alertMsg := dispatcher.FormatAlert(result)

	fmt.Printf("[2/2] Anomaly Analysis: %s\n", alertMsg)
	fmt.Println("--------------------------------------------------")
	fmt.Println("SUCCESS: Cost Anomaly Detection Audit Complete!")
}
