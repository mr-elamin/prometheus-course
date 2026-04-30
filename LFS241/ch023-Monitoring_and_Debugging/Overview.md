# Chapter 23: Monitoring and Debugging Prometheus

## 1. Who Watches the Watcher?
Prometheus and Alertmanager are the "Brain" and "Nervous System" of your infrastructure. If they fail, you are blind. To solve this, SREs use **Meta-Monitoring**: using a separate Prometheus instance to monitor your production Prometheus.

## 2. Metrics-Based Meta-Monitoring
Prometheus exposes its internal health at `/metrics`. 

### Key Health Metrics to Watch:
*   **TSDB Health**: `prometheus_tsdb_head_samples_appended_total` — Is it actually storing data?
*   **Scrape Health**: `prometheus_target_interval_length_seconds` — Are scrapes happening on time?
*   **Alerting Health**: `prometheus_notifications_dropped_total` — Are alerts failing to reach Alertmanager?
*   **Resource Usage**: `process_resident_memory_bytes` and `process_cpu_seconds_total` — Is Prometheus running out of RAM?

### Example Meta-Alert (Ingestion Check)
```yaml
- alert: PrometheusNotIngestingSamples
  expr: rate(prometheus_tsdb_head_samples_appended_total[5m]) == 0
  for: 5m
  labels: { severity: critical }
  annotations:
    summary: "{{$labels.instance}} stopped ingesting data"
```

## 3. The "Dead Man's Switch"
What if **all** your Prometheus servers or your network goes down? You won't get any alerts.
*   **Concept**: Create an alert that is **ALWAYS** firing (e.g., `vector(1)`).
*   **Implementation**: Send this alert to a service like **DeadManSnitch** or **Healthchecks.io**. 
*   **The Result**: If that service stops receiving the "I am alive" heartbeats from Prometheus, it sends you an email/SMS from *outside* your infrastructure.

## 4. Troubleshooting via Logs
Prometheus logs to `stderr`.
*   **Verbosity**: Use `--log.level=debug` only when investigating a specific issue, as it generates huge logs.
*   **Common Log Errors**:
    *   `Error loading config`: Usually a YAML syntax error (e.g., wrong indentation).
    *   `no such file or directory`: Usually a wrong path to rule files or storage.
    *   `out-of-order sample`: Clock drift or multiple systems pushing to the same series.

---
**Next Step**: See [Profiling_Go_Prometheus.md](Profiling_Go_Prometheus.md) for a deep dive into `pprof`.