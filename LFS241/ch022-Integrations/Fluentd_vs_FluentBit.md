# Fluentd vs. Fluent Bit: Choosing Your Log Shipper

In the SRE world, these two tools are often used together, but they serve different purposes. Both are hosted by the CNCF and are used for log collection and forwarding.

### 1. The Core Philosophy
*   **Fluentd**: The "Universal Aggregator." It is written in Ruby (with C for performance-sensitive parts) and is designed to be a central hub for logic and routing.
*   **Fluent Bit**: The "Lightweight Shipper." It is written in pure C and is designed to be as small and fast as possible, perfect for running on every single node/container.

### 2. Feature Comparison Table

| Feature | Fluentd | Fluent Bit |
| :--- | :--- | :--- |
| **Language** | Ruby & C | C |
| **Memory Footprint** | ~40MB - 60MB | ~1MB - 2MB |
| **Plugins** | 1,000+ (Massive ecosystem) | ~100+ (Core plugins only) |
| **Performance** | High (but resource-hungry) | Extremely High (very lean) |
| **Configuration** | Complex logic/routing | Simple pipelines |
| **OTel Integration** | Good | Excellent (native OTLP support) |

### 3. When to use which?

#### Use **Fluent Bit** as an "Agent" (The SRE Standard):
*   You run it as a **DaemonSet** on every Kubernetes node.
*   It reads logs from `/var/log/pods`.
*   It adds Kubernetes metadata (Pod name, Namespace).
*   It sends the logs to a central location (like Fluentd, OpenSearch, or Loki).

#### Use **Fluentd** as an "Aggregator" (The Hub):
*   You run it as a **central service** (1 or 2 high-memory pods).
*   It receives logs from all your Fluent Bit agents.
*   It performs complex tasks: 
    *   "If the log has 'ERROR', send it to Slack."
    *   "If the log is 'DEBUG', send it to S3."
    *   "Parse these 5 different legacy log formats into JSON."

### 4. The Modern Trend: "The Move to OTel"
Many SRE teams are now replacing **both** Fluentd and Fluent Bit with the **OpenTelemetry Collector**. 
*   **Why?** Because the OTel Collector can handle **Metrics and Traces** in addition to Logs, which neither Fluent tool does natively.

Summary: **Fluent Bit** is for the "Edge" (collecting), and **Fluentd** is for the "Center" (processing).
