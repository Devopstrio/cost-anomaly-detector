# Cost Anomaly Detector Architecture

The **Cost Anomaly Detector** is a high-throughput statistical anomaly detection engine for multi-cloud billing streams written in **pure Golang (Go v1.22+)**.

![Cost Anomaly Detector Architecture](images/architecture_diagram.jpg)

## Component Sequence Diagram

```mermaid
graph LR
    Collector[Metric Stream Collector] -->|1. Transmit Data Points| Engine[Statistical Detector Engine]
    Engine --> IsSpike{Is Spike Anomaly Detected?}
    IsSpike -- Anomaly Exceeded --> Dispatcher[Alert Dispatcher Module]
    IsSpike -- Normal Spend --> Logging[Audit Logging Stream]
    Dispatcher -->|2. Dispatch Alerts| Channels["Notification Channels (Slack / Webhooks)"]
```

## Core Engine Modules

1. **Detector Engine (`pkg/detector/engine.go`)**
   - Evaluates current vs baseline cost metrics using customizable threshold multipliers.

2. **Metrics Collector (`pkg/metrics/collector.go`)**
   - In-memory thread-safe buffer storing real-time resource billing streams.

3. **Alert Dispatcher (`pkg/notifier/alert_dispatcher.go`)**
   - Formats anomaly alerts and dispatches warnings to external notification channels.

4. **CLI Entrypoint (`main.go`)**
   - Command-line server entrypoint for running cost anomaly audits.
