# Adapting StatsD and Graphite to Prometheus

Legacy systems often use a **Push** model and a **Hierarchical** (dot-separated) naming convention. Prometheus solves this with specialized "Translator" exporters.

### 1. StatsD Exporter
**The Problem**: StatsD sends UDP packets like `web.prod.login.success:1|c`.
**The Solution**: The StatsD Exporter acts as a "Bucket."
- **Ingest**: It listens for UDP packets.
- **Translate**: You provide a mapping file (`conf.yaml`) to turn dots into labels:
  ```yaml
  mappings:
  - match: web.*.*.*
    name: "http_requests_total"
    labels:
      env: "$1"
      page: "$2"
      status: "$3"
  ```
- **Scrape**: Prometheus scrapes the exporter on `/metrics`.

### 2. Graphite Exporter
**The Problem**: Many older Java/Python apps are hardcoded to "push" to a Graphite IP address on port 2003.
**The Solution**: 
- You point the app's output to the **Graphite Exporter** instead of a Graphite DB.
- The exporter converts the Graphite string `servers.host1.cpu.usage` into a Prometheus metric `cpu_usage{instance="host1"}`.

### 3. Key Difference: State Management
- In native Prometheus, the **App** holds the numbers.
- In StatsD/Graphite Exporters, the **Exporter** holds the state.
- **Warning**: If the StatsD exporter restarts, your counters reset to zero unless you use a persistent backend.
