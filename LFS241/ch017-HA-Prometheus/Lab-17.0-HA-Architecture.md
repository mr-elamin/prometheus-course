# Lab 17.0: Making Prometheus Highly Available (PCA Exam Study Guide)

## 1. The Prometheus HA Philosophy
The most important thing to remember for the PCA exam is that Prometheus **does not use a distributed database (clustering)**. Instead, it uses **Identical Redundancy**.

| Feature | Prometheus HA Approach |
| :--- | :--- |
| **Strategy** | Run two or more identical servers scraping the same targets. |
| **Coordination** | **Zero**. Server A does not know Server B exists. |
| **Data Synchronization** | **None**. If Server A dies and comes back, it has a gap. It does not "sync" from B. |
| **Priority** | **Availability and Alerting Reliability** over Data Consistency. |

---

## 2. Architecture: The "Identical Pair"
Both Prometheus servers have the exact same `prometheus.yml` (except for one label).

### Example: High-Level Workflow
1. **Target:** A web server at `10.0.0.5:8080`.
2. **Prometheus A:** Scrapes `10.0.0.5` every 15s.
3. **Prometheus B:** Scrapes `10.0.0.5` every 15s.
4. Both evaluate the same `alerting_rules.yml`.
5. If the target goes down, **both** fire an alert simultaneously.

---

## 3. The "External Labels" Problem
To identify which Prometheus the data came from, we use `external_labels`.

> **CRITICAL PCA FACT**: `external_labels` are **NOT** stored in the local storage (TSDB). You will **not** see them when querying your local Prometheus UI. They are only appended at the moment data leaves the server (to Alertmanager or Remote Write).

**Prometheus A Config:**
```yaml
global:
  external_labels:
    cluster: 'production'
    replica: 'A'  # Identifies this is the first Prometheus
```

**Prometheus B Config:**
```yaml
global:
  external_labels:
    cluster: 'production'
    replica: 'B'  # Identifies this is the second Prometheus
```

### The Conflict
If Prometheus A sends an alert, it looks like this:
`{alertname="HighCPU", instance="web1", replica="A"}`

If Prometheus B sends the same alert:
`{alertname="HighCPU", instance="web1", replica="B"}`

**Alertmanager sees these as TWO DIFFERENT ALERTS** because the `replica` label is different. It will send you two emails. This is bad!

---

## 4. Solving Deduplication: `alert_relabel_configs`
We must strip the `replica` label **just before** the alert leaves Prometheus.

### Practical Example: `prometheus.yml`
```yaml
alerting:
  alertmanagers:
    - static_configs:
        - targets: ["am-one:9093", "am-two:9093"]
  
  # This is the "Magic" for HA
  alert_relabel_configs:
    - source_labels: [replica]
      action: labeldrop  # Remove the 'replica' label from outgoing alerts
```

**Result:**
*   Both Prometheus servers send: `{alertname="HighCPU", instance="web1"}`
*   Alertmanager sees the exact same label set.
*   **Alertmanager Deduplication logic kicks in** and sends you only **ONE** notification.

---

## 5. Querying HA Pairs (Grafana Strategies)
When you have two servers with the same data, how do you show them in one Grafana dashboard?

### Strategy A: Load Balancer (Round Robin)
*   **Setup:** Use Nginx or HAProxy in front of the two Prometheus instances.
*   **Pros:** Shares query load.
*   **Cons:** "Jittery" graphs. Since Scrape A and Scrape B don't happen at the exact same microsecond, refreshing the dashboard might show slightly different values.

### Strategy B: Thanos / Cortex / Mimir (Advanced)
*   **Strategy:** Use a "Sidecar" or "Querier" that fetches from both and "de-duplicates" the data points in real-time.
*   **Note:** This is usually beyond the basic Prometheus setup but common in large enterprises.

### Strategy C: Fallback (Active/Passive)
*   **Setup:** Configure the Load Balancer to always hit Prometheus A. If it's down, hit Prometheus B.
*   **Pros:** Stable, consistent graphs.

---

## 6. PCA Exam: HA Key Facts
1.  **Does Prometheus have built-in clustering?** No.
2.  **How do you deduplicate alerts?** Use `alert_relabel_configs` to `labeldrop` the replica label.
3.  **What happens if a disk fails on one replica?** Since they aren't clustered, you lose that data segment on that specific replica.
4.  **Are scrape intervals synchronized?** No. They will likely be milliseconds or seconds apart.

---

## 7. Configuration Example (Lab 17 Playbook)
Imagine we are deploying two replicas in our `docker-compose.yml`.

### Prometheus-A `prometheus.yml`
```yaml
global:
  external_labels:
    replica: prom-a
alerting:
  alert_relabel_configs:
    - action: labeldrop
      regex: replica
```

### Prometheus-B `prometheus.yml`
```yaml
global:
  external_labels:
    replica: prom-b
alerting:
  alert_relabel_configs:
    - action: labeldrop
      regex: replica
```
