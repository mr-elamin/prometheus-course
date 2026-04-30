# Adapting StatsD and Graphite to Prometheus

Legacy systems often use a **Push** model and a **Hierarchical** (dot-separated) naming convention. Prometheus solves this with specialized "Translator" exporters.

### 1. What is StatsD?
StatsD was originally a simple daemon developed by Etsy. It is the **ancestor** of modern metrics systems.

*   **How it works**:
    1.  **UDP Fire-and-Forget**: Your application sends a tiny UDP packet every time an event happens (e.g., a user logs in).
    2.  **Naming**: It uses a "Dot" hierarchy: `service.env.metric_name`. 
    3.  **Low Overhead**: Because it uses UDP, it doesn't wait for a response. If the monitoring server is down, the application doesn't slow down—it just keeps going.
*   **The Architecture**:
    *   **Instrumentation**: You use a StatsD library in your code.
    *   **The Daemon (Server)**: A central agent listens for these UDP packets, aggregates them (sums them up), and then flushes them to a database like Graphite every 10 seconds.

**Example Payload**: `web.prod.login.success:1|c`
- `web.prod.login.success`: The hierarchy.
- `1`: The value.
- `|c`: The type (c = Counter).

---

### 2. StatsD Exporter (The "Bridge")
**The Problem**: StatsD sends UDP packets like `web.prod.login.success:1|c`. Prometheus cannot "hear" UDP packets; it only "pulls" HTTP.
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
- **Scrape**: Prometheus scrapes the StatsD Exporter on `/metrics`.

### 2. Graphite Exporter
**The Problem**: Many older Java/Python apps are hardcoded to "push" to a Graphite IP address on port 2003.
**The Solution**: 
- You point the app's output to the **Graphite Exporter** instead of a Graphite DB.
- The exporter converts the Graphite string `servers.host1.cpu.usage` into a Prometheus metric `cpu_usage{instance="host1"}`.

### 3. What is Graphite?
If StatsD is the "Messenger," **Graphite** is the "Library" where the messages were stored. It was released in 2008 (4 years before Prometheus).

*   **Components**: 
    1.  **Carbon**: A service that listens for metrics and writes them to disk.
    2.  **Whisper**: A specialized file format (similar to fixed-size circular buffers) for storing time-series data.
    3.  **Graphite-Web**: A UI for viewing graphs.
*   **The Identity Crisis**: Like StatsD, Graphite uses **hierarchical names** (`app.server01.cpu`). It does **not** have labels. If you want to see the average CPU for "all servers," you have to use complex wildcard functions like `summarize(app.*.cpu, "avg")`.

---

### 4. Should an SRE use these in a NEW implementation?
**Short Answer: NO.**

*   **Labels are King**: Modern observability (Prometheus/Cortex/Thanos) is built on labels. Hierarchical systems (StatsD/Graphite) are too rigid for modern containers and Kubernetes, where hostnames change every minute.
*   **Pull vs. Push**: Pull-based systems (Prometheus) provide "Monitoring for the Monitor"—if Prometheus can't scrape an app, it immediately knows the app is down. In StatsD, if an app stops sending metrics, the graph just goes flat; you don't know if the app is dead or just "quiet."
*   **Interoperability**: Almost every modern tool (Istio, Envoy, Kafka) comes with a Prometheus `/metrics` endpoint built-in. Almost nothing new is being built specifically for StatsD.

**Judgment**: You should only use these if you are inheriting an old "Legacy" system (e.g., a 10-year-old Java monolith) that you cannot afford to re-calculate with Prometheus libraries yet.
