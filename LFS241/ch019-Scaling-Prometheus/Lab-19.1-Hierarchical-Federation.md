# Lab 19.1: Hierarchical Federation (Multi-Cluster Setup)

## Scenario
You are managing a multi-cluster environment. 
1.  **Cluster A**: A High-Availability (HA) pair (`prometheus-a` and `prometheus-b`) monitoring the core infrastructure.
2.  **Cluster B**: A standalone instance (`prometheus-cluster-b`) monitoring a separate division.
3.  **Global Server**: A parent Prometheus (`prometheus-global`) that aggregates high-level metrics from both clusters.

---

## Step 1: Verify the Children
First, ensure your child servers are running and identifying themselves correctly.

1.  **Cluster A (HA Pair)**: 
    *   Open `prometheus-a:9090` and `prometheus-b:9090`.
    *   Check `Status -> Configuration`. You should see `external_labels`:
        *   `cluster: cluster-a`
        *   `replica: a` (on server A) and `replica: b` (on server B).
2.  **Cluster B (Standalone)**:
    *   Open `prometheus-cluster-b:9090`.
    *   Check `Status -> Configuration`. You should see `external_labels`:
        *   `cluster: cluster-b`

---

## Step 2: Implement Recording Rules (The "Contract")
Federated servers should only exchange aggregated data, not raw metrics.

1.  **Cluster A Rules**: Check `rules/demo_rules.yml`. Ensure metrics start with `job:`.
2.  **Cluster B Rules**: Check `rules-cluster-b/cluster_b_rules.yml`.
    *   Example Rule: `job:node_memory_utilization:percent`

---

## Step 3: Configure the Global Parent
The Global server uses the `/federate` endpoint to pull these rules.

**File: `prometheus-global.yml`**
```yaml
scrape_configs:
  - job_name: 'federate'
    honor_labels: true  # CRITICAL: Keeps 'cluster-a' and 'cluster-b' labels!
    metrics_path: '/federate'
    params:
      'match[]':
        - '{__name__=~"job:.*"}' # Pull only recorded rules
    static_configs:
      - targets:
        - 'prometheus-a:9090'        # Only scrape ONE of the HA pair to avoid duplicates
        - 'prometheus-cluster-b:9090' # Scrape the standalone Cluster B
```

---

## Step 4: Verification (The "Global View")

1.  **Open Global Prometheus**: `http://localhost:9099` (Mapping defined in docker-compose).
2.  **Verify Targets**: Go to `Status -> Targets`. You should see two endpoints in the `federate` job.
3.  **Query Aggregated Data**:
    *   Query: `job:demo_api_request_duration_seconds_count:rate5m`
    *   **Observation**: You should see results with the label `cluster="cluster-a"`.
4.  **Verify Cluster B**:
    *   Query: `job:node_memory_utilization:percent`
    *   **Observation**: You should see results with the label `cluster="cluster-b"`.

---

## Step 5: Lab Summary Analysis
*   **Why only scrape `prometheus-a`?** If we scraped both `a` and `b`, the Global server would store duplicate data for `cluster-a`.
*   **Why `honor_labels: true`?** Without it, the Global server would overwrite the child's labels (like `job="demo"`) with its own scrape job label (`job="federate"`).
*   **Scaling impact**: The Global server only stores the results of calculations, reducing its resource usage significantly compared to child servers.

