# Chapter 15: Pushing Data (Pushgateway)

## 1. Core Concept: Why Push?
Prometheus is **Pull-based** by design. Pulling is better for:
- **Health monitoring**: If a scrape fails, the target is `up=0`.
- **Target control**: Prometheus decides how often to scrape.
- **Service Discovery**: Automatic detection of new targets.

### When Pull Breaks Down (The Use Cases)
1. **Short-lived Jobs**: Batch jobs that finish in seconds (before a 15s scrape interval can find them).
2. **Network/Security Constraints**: Prometheus cannot reach the target (e.g., behind a NAT/Firewall), but the target can reach out to a central point.

---

## 2. The Pushgateway Architecture
The Pushgateway acts as a **Metrics Cache/Middleman**.

```mermaid
graph LR
    BatchJob1[Batch Job A] -- POST/PUT --> PGW[Pushgateway]
    BatchJob2[Batch Job B] -- POST/PUT --> PGW
    PGW -- Scrape /metrics --> Prom[Prometheus]
```
### Key Characteristics
- **TTL-less**: It **never forgets** metrics. If a job stops running, its last metrics stay in the Pushgateway forever until manually deleted.
- **Stateless Exporter**: It does not aggregate (sum) metrics. It just overwrites the previous value for a specific label set.
- **Grouping Labels**: Metrics are stored in "groups" based on labels (usually `job`). 

### Persistence & Memory (The Truth)
*   **Default Behavior**: By default, the Pushgateway only keeps metrics in **RAM**. 
*   **The Risk**: If the Pushgateway container or process restarts, **ALL metrics are lost** (you will see an empty UI).
*   **The Fix**: In production, you use the `--persistence.file` flag (e.g., `--persistence.file=/data/pushgateway.data`) to save the metrics to disk every N minutes.

### Grouping and Conflicts
*   **Isolation**: Every job **should** push to its own group (using a unique `job` or `instance` label in the URL).
*   **Conflict Prevention**: If Job A and Job B both push to `.../job/backup`, they will **overwrite each other's data**.
*   **Best Practice**: Always use a unique URL for each instance of a job:
    *   Job 1: `.../job/backup/instance/srv-1`
    *   Job 2: `.../job/backup/instance/srv-2`
    *   These are stored as **two separate groups** and will never conflict.

---

## 4. API Structure: Path-Based Labeling
The Pushgateway behaves differently depending on the HTTP method used. Crucially, these operations only affect the **specific group** defined in the URL (e.g., `job="my_backup"`), never other groups.

| Method | Scope of Change | Result |
| :--- | :--- | :--- |
| **POST** (Update) | Specific Metrics in body | **Merge**: If the group has `metric_A` and you POST `metric_B`, both will coexist. |
| **PUT** (Replace) | Entire Group in URL | **Overwrite**: If the group has `metric_A` and you PUT `metric_B`, `metric_A` is **deleted**. |
| **DELETE** (Remove) | Entire Group in URL | **Wipe**: All metrics in that specific group are removed immediately. |

### Practical Example of PUT vs POST:
1. **Initial State**: You push `backups_total` using POST.
2. **Action A (POST)**: You push `backup_duration_seconds`. The group now has **both** metrics.
3. **Action B (PUT)**: You push `backups_total` again. The `backup_duration_seconds` metric is **deleted** from the group because PUT replaces the entire set.

---

## 4. API Structure: Path-Based Labeling
The Pushgateway uses the URL path to determine which "group" (labels) the metrics belong to.

**Base URL Pattern:**
`http://<pushgateway-ip>:9091/metrics/job/<JOB_NAME>[/<LABEL_NAME>/<LABEL_VALUE>...]`

### Label Mapping (The Exam "Magic"):
| URL Path | Resulting Labels in Prometheus |
| :--- | :--- |
| `/metrics/job/backup` | `{job="backup"}` |
| `/metrics/job/backup/instance/srv1` | `{job="backup", instance="srv1"}` |
| `/metrics/job/backup/env/prod/team/it` | `{job="backup", env="prod", team="it"}` |

> **IMPORTANT**: If you only use `/job/my_backup`, the `instance` label will be empty (`instance=""`). For unique identification across multiple servers, you should always include the instance at the end of the URL.

---

## 5. Critical Exam Knowledge: "The Gotchas"
These are classic PCA exam topics:
1. **Single Point of Failure**: If Pushgateway goes down, you lose visibility into *all* batch jobs.
2. **No Up Metric**: Since Prometheus scrapes the Gateway, the `up` metric tells you the Gateway is alive, **not** that the Batch Job is alive.
3. **Manual Cleanup**: You must `DELETE` metrics via API or UI when a job is retired, or Prometheus will scrape stale data into the TSDB forever.
4. **`honor_labels: true`**: **CRITICAL**. 
   - Without this: Prometheus replaces the job label of the pushed metric with its own (`job="pushgateway"`).
   - With this: Prometheus respects the job label attached by the batch job (e.g., `job="demo_batch_job"`).

---

## 6. Lab 15 Reference: Simulation
### Pushing a Gauge
```bash
cat <<EOF | curl --data-binary @- http://localhost:9091/metrics/job/my_backup
# TYPE backup_last_success_timestamp_seconds gauge
backup_last_success_timestamp_seconds $(date +%s)
EOF
```

### Deleting Metrics (Cleanup)
```bash
curl -X DELETE http://localhost:9091/metrics/job/my_backup
```

---

## 7. Useful PromQL for Batch Jobs
How to check if a backup failed to run in the last 2 hours:
```promql
# Current time minus the last success timestamp
time() - backup_last_success_timestamp_seconds > 7200
```
