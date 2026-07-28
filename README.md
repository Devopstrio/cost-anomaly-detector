<div align="center">

<img src="https://raw.githubusercontent.com/Devopstrio/.github/main/assets/Browser_logo.png" height="90" alt="Devopstrio Logo" />

# cost-anomaly-detector

### High-Performance Statistical Cost Spike & Billing Anomaly Detector in Golang

[![Build Status](https://img.shields.io/badge/Build-Passing-10B981?style=flat-square)](https://devopstrio.co.uk)
[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8.svg?style=flat-square)](https://go.dev)
[![Statistical FinOps](https://img.shields.io/badge/FinOps-Anomaly_Detection-8B5CF6?style=flat-square)](https://devopstrio.co.uk)

</div>

---

## ⚡ Technical Overview & Engine Scope

The **Cost Anomaly Detector** is a high-throughput statistical anomaly detection engine for multi-cloud billing streams written in **pure Golang (Go v1.22+)**.

It continuously ingests cloud resource spending data points, computes statistical ratio deviations against historical baselines, and dispatches real-time alerts to FinOps teams.

![Cost Anomaly Detector Architecture](docs/images/architecture_diagram.jpg)

---

## 🔄 Anomaly Detection Sequence Flow

```mermaid
graph LR
    Collector[Metric Stream Collector] -->|1. Transmit Data Points| Engine[Statistical Detector Engine]
    Engine --> IsSpike{Is Spike Anomaly Detected?}
    IsSpike -- Anomaly Exceeded --> Dispatcher[Alert Dispatcher Module]
    IsSpike -- Normal Spend --> Logging[Audit Logging Stream]
    Dispatcher -->|2. Dispatch Alerts| Channels["Notification Channels (Slack / Webhooks)"]
```

---

## 📂 Repository Directory Layout

```
cost-anomaly-detector/
├── .github/
│   └── workflows/
│       └── detector-ci.yml      # Go 1.22 CI test pipeline
├── docs/
│   ├── ARCHITECTURE.md          # Architectural specification document
│   ├── deployment-guide.md      # Deployment manual
│   └── images/
│       └── architecture_diagram.jpg # Visual blueprint diagram
├── pkg/
│   ├── detector/
│   │   ├── engine.go            # Statistical anomaly engine
│   │   └── engine_test.go       # Engine unit tests
│   ├── metrics/
│   │   ├── collector.go         # Billing metrics buffer
│   │   └── collector_test.go    # Collector unit tests
│   └── notifier/
│       ├── alert_dispatcher.go  # Alert notification dispatcher
│       └── alert_dispatcher_test.go # Dispatcher unit tests
├── main.go                      # Go CLI server entrypoint
├── main_test.go                 # Integration test suite
├── go.mod                       # Go module manifest
├── .gitignore                   # Git ignore file
└── README.md                    # Engine documentation
```

---

## 🚀 Quick Start Guide

### 1. Build Go Server Binary

```bash
# Clone repository
git clone https://github.com/Devopstrio/cost-anomaly-detector.git
cd cost-anomaly-detector

# Build server binary
go build -o detector-server main.go
```

### 2. Execute Anomaly Engine

```bash
./detector-server
```

### 3. Run Native Go Test Suite

```bash
go test -v ./...
```

<div align="center">

<sub>&copy; 2026 Devopstrio &mdash; Engineering Uninterrupted Global Workforce Productivity.</sub>

</div>
