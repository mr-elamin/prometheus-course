# Chapter 19: Scaling Prometheus (PCA Exam Study Guide)

## 1. Why Scale? (The Thresholds)
A single Prometheus server is vertically scalable (more CPU/RAM/Disk), but eventually you hit limits:
1.  **Ingestion Rate**: Too many samples per second for the TSDB.
2.  **Cardinality**: Too many unique label combinations (User IDs, Pod names) causing OOM (Out of Memory).
3.  **Query Load**: Too many complex dashboards/alerts running at once.
4.  **Storage**: Disk fills up too fast even with 15-day retention.

---

## 2. Scaling Strategy 1: Functional Sharding
**Definition**: Splitting Prometheus servers by team, service, or environment.
*   **Example**: 
    *   `prometheus-db`: Monitors only PostgreSQL and MySQL.
    *   `prometheus-apps`: Monitors only the Java/Go microservices.
*   **Pros**: Team independence, smaller blast radius (if one Prom dies, the other lives).
*   **Cons**: No "Global View" without extra tools (like Grafana).

---

## 3. Scaling Strategy 2: Hierarchical Federation
**Definition**: A "Tree" structure. Child servers scrape raw data; Parent servers pull "Aggregated" metrics from children.
*   **Key Endpoint**: `/federate`
*   **Key Concept**: Children do the heavy lifting (calculating rates/sums); Parent only stores the result.

### Implementation Checklist:
*   **External Labels**: Children MUST have unique labels (e.g., `cluster="prod-a"`, `cluster="prod-b"`).
*   **Honor Labels**: The Parent MUST use `honor_labels: true` to avoid overwriting the child's labels.
*   **Match[]**: The Parent uses `params` with `match[]` to select exactly which metrics to pull.

---

## 4. Scaling Strategy 3: Horizontal Mod-Sharding
**Definition**: For when a **single service** is too big for one Prometheus. 
*   **How it works**: Multiple identical Prometheus instances use `hashmod` relabeling to split a single list of targets.
*   **Math**: `hash(__address__) % Total_Shards`. 
*   **Implementation**: Every shard has the same target list (e.g., from Service Discovery), but filters them.

### Example for 3 Shards:
All shards use `modulus: 3`. The only difference is the `regex` value:
1.  **Shard 0**: `regex: 0` (Keeps targets where remainder is 0)
2.  **Shard 1**: `regex: 1` (Keeps remainder 1)
3.  **Shard 2**: `regex: 2` (Keeps remainder 2)

**Config Snippet (Relabel Config for Prometheus-0):**
```yaml
relabel_configs:
  - source_labels: [__address__]
    modulus: 3 # The numbers of total prometehus servers to distribute the load balancing (prometheus-0,1,2 always start with 0).
    target_label: __tmp_hash
    action: hashmod # this MD5 hash the value of __address__ (e.g., 10.0.0.5:9100), devide the MD5 hased value by the total prometheus servers (MD5/3) and save the reminder in __tmp_hash (the reminder will be always btween 0 and 2 so first prometheus must start with 0 and this mechanism will distribute all the shared targest equally btween the three servers, if we have 1000 Targest, every server will get about 333 targets)
  - source_labels: [__tmp_hash]
    regex: 0  # This is the ID of this prometheus-0,  Change to 1 or 2 for other shards. if the reminder in __tmp_hash match this prometheus ID, keep it, otherwise the __address__ will not be scraped, will be scrapped by prometheus 1 or 2
    action: keep
```

*   **PCA Tip**: This splits data on "non-natural" boundaries. You **must** use a Global Parent (Federation) or a tool like Thanos to see the "whole picture" again.

---

## 5. PCA Exam "Cheat Sheet"

| Strategy | When to use? | Key Feature |
| :--- | :--- | :--- |
| **Functional** | Teams want their own monitoring | Different Scrape Targets |
| **Federation** | Multiple Regions / Datacenters | `/federate` + `honor_labels` |
| **Mod-Sharding** | Single job is too massive | `hashmod` relabeling |
| **Solution (A)** | Remote Write / Thanos / Cortex | Long-term storage & Global Query |

---

## 6. Summary: The "Thanos/Cortex" Alternative
While Federation is built-in, it has limits. Modern SRE teams use **Remote Write** to send data to systems designed for **Long-term Retention** and **Multi-tenant** scaling:

1.  **Thanos** (Self-Hosted): Uses sidecars to store data in Object Storage (S3/GCS). Great for "Global Query" across many shards.
2.  **Mimir / Cortex** (Self-Hosted): Microservices-based systems that receive data via `remote_write`.
3.  **Grafana Cloud / AWS Managed Prometheus**: SaaS versions of the above (No infrastructure to manage).

**Key Advantage**: Unlike Federation (which only pulls *aggregated* rules), these systems can store **all raw data** for years.
