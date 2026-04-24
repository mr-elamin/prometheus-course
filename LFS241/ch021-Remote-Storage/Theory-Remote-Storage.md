# Chapter 21: Remote Storage Integrations

## 1. Why Remote Storage?
Prometheus's local storage is intentionally limited. It is designed for **short-term operational monitoring** (default 15 days). For long-term history, compliance, or global analysis, you need Remote Storage.

### The Problem:
*   **Scalability**: A single disk eventually fills up.
*   **Durability**: If the node/disk dies, the history is gone.
*   **Global View**: No easy way to query data across 10 different clusters.

---

## 2. Remote Write vs. Remote Read
Prometheus provides two standardized interfaces for integration.

| Feature | **Remote Write** | **Remote Read** |
| :--- | :--- | :--- |
| **Direction** | Prometheus $\rightarrow$ Storage | Prometheus $\leftarrow$ Storage |
| **Data Flow** | Push (Real-time batches) | Pull (On-demand for queries) |
| **Processing**| Data is "pushed" from the WAL. | Prometheus requests raw data and runs PromQL locally. |
| **Protocol** | Snappy-compressed Protobuf over HTTP | Snappy-compressed Protobuf over HTTP |

---

## 3. Architecture Comparison: Cortex vs. Thanos
These are the two most popular open-source solutions for scaling Prometheus.

### Cortex (Push-Based / Remote Write)
Cortex is a **Microservices-based** system. It receives data via `remote_write`.
*   **Best for**: Highly multi-tenant environments (different teams/companies).
*   **Workflow**: Prometheus sends data $\rightarrow$ Cortex Ingesters $\rightarrow$ Long-term Storage (S3/DynamoDB).
*   **Querying**: Cortex has its own "Query Frontend" that evaluates PromQL.

### Thanos (Pull-Based / Sidecar)
Thanos uses a **Sidecar** to upload local Prometheus blocks to Object Storage.
*   **Best for**: Teams already running Prometheus who want long-term storage without changing their scraping setup.
*   **Workflow**: 
    1.  **Prometheus** writes 2h blocks to disk.
    2.  **Thanos Sidecar** detects the block and uploads it to S3/GCS/MinIO.
    3.  **Thanos Querier** talks to the Sidecar (for fresh data) and the **Store Gateway** (for old data) to give a unified view.

---

## 4. Simplified Thanos Architecture Diagram
```mermaid
graph TD
    subgraph "Prometheus Cluster"
        P[Prometheus Server] -- Writes Blocks --> D[(Local Disk solo)]
        S[Thanos Sidecar] -- Reads --> D
        S -- Uploads --> OBS[(Object Storage S3/MinIO)]
    end

    subgraph "Query Layer"
        Q[Thanos Querier] -- Grpc/Fresh Data --> S
        Q -- Grpc/Old Data --> SG[Thanos Store Gateway]
        SG -- Reads --> OBS
    end

    User[Grafana / User] -- PromQL --> Q
```

---

## 5. Decision Matrix: Which one to choose?

| Feature | Prometheus Local | Thanos | Cortex / Mimir |
| :--- | :--- | :--- | :--- |
| **Retention** | Days (15d default) | Years | Years |
| **Setup Complexity**| Zero (Built-in) | Medium (Sidecars) | High (Many Microservices) |
| **Data Locality** | Local Disk | Object Storage (S3) | Object Storage (S3) |
| **Multi-tenancy** | No | Basic | Native / Strong |
| **Global View** | No | Yes | Yes |

---

## 6. Implementation Checklist
To prepare for the lab, ensure your `prometheus.yml` has `external_labels`. This is **mandatory** for remote storage so the systems can differentiate which Prometheus server sent the data.

```yaml
global:
  scrape_interval: 15s
  external_labels:
    site: prod-us-east-1
    replica: A
```