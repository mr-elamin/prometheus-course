# Lab 21.2: Setting up Remote Storage via Thanos

Thanos is an **Object Storage-backed** solution. It doesn't receive "live" data; it ships **fully persisted 2h blocks**.

## 1. Thanos Sidecar Strategy
Unlike Cortex, which uses `remote_write`, Thanos uses a **Sidecar** to detect when Prometheus finishes writing a local block (every 2 hours) and then uploads it to **S3** (or **MinIO** in our lab).

### Two Key Requirements:
1.  **Block Durations**: Prometheus must be told to write blocks of a fixed size (2h).
2.  **External Labels**: Thanos needs labels like `cluster="prod"` to differentiate who uploaded the block.

---

## 2. Config Tweaks for Thanos
We will modify our `prometheus` container to include these flags:

```bash
--storage.tsdb.min-block-duration=2h
--storage.tsdb.max-block-duration=2h
```

And update `prometheus.yml` with:

```yaml
global:
  external_labels:
    prometheus: main  # Mandated by Thanos for tagging blocks
```

---

## 3. Thanos Components Breakdown

| Component | Port | Goal |
| :--- | :--- | :--- |
| **Thanos Sidecar** | 10901 | Uploads blocks to S3. Exposes Prometheus's data to Querier. |
| **MinIO** | 9000 | The **S3-compatible** Storage for our blocks. |
| **Thanos Store** | 10901 | Reads "Old" blocks from MinIO. |
| **Thanos Querier** | 10902 | The "Brain." It talks to Sidecar (New) + Store (Old) to give a single view. |

---

## 4. Why Use Thanos over Cortex?
*   **Efficiency**: Shipping full 2h blocks is much more efficient than sending constant HTTPS POST batches.
*   **Built-in Deduplication**: If you have two Prometheus servers (master/slave) scraping the same thing, Thanos Querier will **automatically merge** the two resulting series into one.
*   **Historical Access**: Thanos can store data for 10 years in **Object Storage** (cheap!), while your local Prometheus only keeps the last 2 hours.

---

## 5. Summary: The Thanos Lifecycle
1.  **Scrape**: Prometheus scrapes data into RAM.
2.  **Commit**: Every 2h, Prometheus writes a "Block" folder to `/prometheus/data`.
3.  **Ship**: **Thanos Sidecar** detects the new folder and uploads it to **MinIO**.
4.  **Query**: You ask **Thanos Querier** for data. It asks the Sidecar (for the last 2h) and the Store Gateway (for data older than 2h). 

**Result**: You see 1 year of data in **one single graph**, even though Prometheus only has the last few minutes.