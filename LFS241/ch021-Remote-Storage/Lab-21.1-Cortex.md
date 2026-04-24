# Lab 21.1: Setting up Cortex-based Remote Storage

In this lab, we will integrate our local Prometheus with **Cortex**, a horizontally scalable version of Prometheus.

## 1. Prerequisites
1.  **Network**: We must ensure all containers are on the same Docker network (`lab`).
2.  **External Labels**: Update `prometheus.yml` to include `external_labels`.

---

## 2. Setting Up Cortex
We will use a simplified "All-in-one" Cortex setup for this lab.

### Step 1: Initialize Cortex
We will use Docker Compose to bring up Cortex and its dependency (SeaweedFS to emulate S3 storage).

**Cortex Endpoint**: `http://cortex:9009/api/prom/api/v1/push`

### Step 2: Configure Prometheus for Remote Write
Add these lines to the top level of your `prometheus.yml`:

```yaml
remote_write:
  - url: http://cortex:9009/api/v1/push
    headers:
      X-Scope-OrgID: "cortex"

remote_read:
  - url: http://cortex:9009/api/prom/api/v1/read
    headers:
      X-Scope-OrgID: "cortex"
```

---

## 3. Verifying the Integration

1.  **Check Traffic**: Go to the Prometheus **Status -> Remote Write** page. You should see successful push statistics.
2.  **The "Crash Test"**: 
    1.  Delete your local Prometheus data (`rm -rf /prometheus/data/*`).
    2.  Restart Prometheus.
    3.  Query historical data. 
    4.  **Result**: You can still see old data because Prometheus is transparently fetching it from Cortex via **Remote Read**!

---

## 4. Why the `X-Scope-OrgID` Header?
Cortex is **Multi-tenant**. It uses this header to isolate data between different teams.
*   `tenant-a` cannot see `tenant-b`'s data.
*   This allows a single Cortex cluster to serve thousands of independent Prometheus servers safely.

---

## 5. Summary: The Cortex Ingestion Path
1.  **Sample Scraped**: Prometheus keeps it in RAM/WAL.
2.  **Batching**: Every few seconds, Prometheus gathers samples.
3.  **Compression**: Batches are compressed using **Snappy**.
4.  **Push**: HTTP POST to Cortex.
5.  **Acknowledge**: Cortex confirms receipt. If it fails, Prometheus retries with exponential backoff.