# Developer & Deployment Guide: Cost Anomaly Detector

This guide outlines installation, Golang compilation, execution, and testing procedures.

## 1. Installation & Binary Build

```bash
git clone https://github.com/Devopstrio/cost-anomaly-detector.git
cd cost-anomaly-detector

# Build Go server binary
go build -o detector-server main.go
```

## 2. Execute Anomaly Detector CLI

```bash
./detector-server
```

## 3. Run Native Go Test Suite

```bash
go test -v ./...
```
