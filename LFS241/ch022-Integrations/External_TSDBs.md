# Exporting Data to Other TSDBs

Sometimes Prometheus is the **Collector**, but something else is the **Archive**.

### 1. The `remote_write` Bridge
As we saw with Cortex, `remote_write` is the primary way to move data. Many other databases support this natively:
- **InfluxDB**: Can receive Prometheus data and store it in its own format.
- **TimescaleDB**: A Postgres-based TSDB that has a "Prometheus Adaptor."
- **ClickHouse**: High-performance column store often used for massive long-term metric archives.

### 2. Library-Level Exporting
Some Prometheus client libraries (Go, Python) allow you to send data to two places from the code itself.
- **Example**: Your Go app can register a `GraphiteBridge`. When the app collects a metric, it both:
  1.  Saves it for Prometheus to scrape.
  2.  Immediately pushes it to a Graphite server.

### 3. Which approach when?
- **Use `remote_write`** if you want a "Global View" or a disaster recovery backup of your entire Prometheus server.
- **Use Library-level bridging** if you only want a specific application's metrics to go to a legacy system without reconfiguring your whole Prometheus infrastructure.
