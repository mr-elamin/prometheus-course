# OpenTelemetry (OTel) and Prometheus

OpenTelemetry is the "Future Proof" way to do observability. It aims to standardize how we collect data so we aren't locked into one vendor.

### 1. The Core Component: The OTel Collector
Think of the OTel Collector as a **Smart Traffic Controller**.

- **Receivers**: It can receive data in many formats (OTLP, Jaeger, Prometheus, StatsD).
- **Processors**: It can filter sensitive data, batch requests, or add "Resource Attributes" (e.g., `k8s.pod.name`).
- **Exporters**: It can send that data to Prometheus, Honeycomb, Datadog, or an S3 bucket simultaneously.

### 2. The Three-Way Integration
1.  **OTel to Prometheus (Scrape)**: The OTel Collector can scrape your apps and then expose a `/metrics` endpoint for Prometheus to pull.
2.  **OTel to Prometheus (Remote Write)**: The OTel Collector can receive OTLP data and "push" it directly into Prometheus's `remote_write` endpoint (or Cortex/Thanos).
3.  **Prometheus to OTel**: Newer versions of Prometheus can emit OTLP directly to a collector.

### 3. Why use OTel?
*   **Unified Agent**: Instead of running a Prometheus Exporter, a Jaeger Agent, and a Fluentd agent, you just run **one** OTel Col binary.
*   **Offloading**: Your application sends data to `localhost:4317` (fast) and moves on. The Collector handles the "heavy lifting" of retrying and talking to the remote database.
*   **Metadata Enrichment**: The Collector is excellent at "sniffing" the environment (e.g., "I'm running on AWS Instance X in Subnet Y") and adding those labels to your metrics automatically.
