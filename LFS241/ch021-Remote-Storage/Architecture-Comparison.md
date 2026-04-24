# Remote Storage Architecture: Cortex vs. Thanos

| Feature | **Cortex** (Mimir) | **Thanos** |
| :--- | :--- | :--- |
| **Philosophy** | **"Push"** (Centralized) | **"Sidecar"** (Distributed) |
| **Ingestion** | `remote_write` Stream | TSDB Block Upload (Sidecar) |
| **Latency** | Near Real-time | ~2 hours (wait for block) |
| **Architecture** | Single-image (Monolithic) OR Microservices | Multi-service (Sidecar, Store, Query) |
| **Multi-tenancy** | **Native** (Strict Isolation via Headers) | Label-based (Logical Isolation) |
| **Freshness** | Live (< 1s) | Live (< 1s) |
| **Setup Cost** | Memory-heavy Ingesters | Storage-heavy Store-Gateways |

## Detailed Comparison

### 1. The Strategy
- **Cortex** acts as a "Big Prometheus" in the cloud. Many small Prometheuses push their data to one central Cortex cluster.
- **Thanos** is an extender. You keep your Prometheus as it is, and Thanos adds long-term storage and a "Global View" on top.

### 2. Multi-tenancy
- **Cortex** was built specifically for "Prometheus as a Service." It uses the `X-Scope-OrgID` HTTP header to strictly segregate data between different organizations in the same database.
- **Thanos** is harder to set up for true multi-tenancy as it requires separate query/store components or complex label-based filtering.

### 3. Components
- **Cortex** (in your version `v1.18.1`) runs all internal roles (**Distributor, Ingester, Querier, Store-Gateway**) inside **one single image**.
- **Thanos** requires separate binaries for each role (Sidecar to read, Store to query S3, Query to proxy).

---

## 4. When to use which?
| Use **Cortex** if... | Use **Thanos** if... |
| :--- | :--- |
| You need **Native Multi-tenancy**. | You want to add long-term storage with **minimal changes**. |
| You want **Real-time** persistence in S3. | You have many independent servers and want a **Global View**. |
| You want to scale ingestion and querying independently. | You want to save bandwidth (only query results travel far). |

---

## 5. Core Components Breakdown

### **Cortex Components (Monolithic in your Lab)**
In your setup, all these components run inside a **single container**, but they perform these distinct internal roles:
*   **Distributor**: The entry point. Receives `remote_write` data from Prometheus, validates it, and replicates it across multiple Ingesters.
*   **Ingester**: The "hot storage." It holds incoming samples in memory and batches them. It eventually flushes them to S3 (SeaweedFS) as persistent blocks.
*   **Querier**: The "brain." It handles PromQL queries by fetching recent data from Ingesters and historic data from the Store Gateway.
*   **Store Gateway**: The "librarian." It indexes and serves the "cold data" (blocks) stored in S3/SeaweedFS so the Querier can find them.

### **Thanos Components (Distributed by Design)**
In Thanos, each role typically runs as an **independent service (container/pod)**:
*   **Sidecar**: Runs next to Prometheus. It "ships" finished blocks to S3 and provides a gRPC interface for the Query component to read local "live" data.
*   **Store Gateway**: Acts as a proxy for the data in S3. It allows Thanos Query to see and fetch historic blocks without downloading the whole bucket.
*   **Query (Proxy)**: The central aggregator. It talks to Sidecars (for live data) and Store Gateways (for old data) to provide a "Global View."
*   **Compactor**: (Optional but critical) A background job that sits on top of S3. It merges small blocks into larger ones and applies retention policies.

## 6. Deployment Patterns
*   **Cortex (All-in-One)**: Perfect for labs and small/medium loads. You get all the power of a distributed system in a single process.
*   **Thanos (Sidecar-Model)**: Better for "Greenfield" or "Hybrid" clouds where you want each team to manage their own Prometheus, but still have central visibility.



## 5. When to use Cortex?
Use **Cortex** if you want to provide "Monitoring as a Service." 
*   **Case 1**: You have 100 teams and don't want to manage 100 long-term storage configurations.
*   **Case 2**: You need strict isolation (Tenant A cannot see Tenant B).
*   **Case 3**: You want to scale ingestion and querying independently.

## 6. When to use Thanos?
Use **Thanos** if you already have a working Prometheus setup and just want long-term storage.
*   **Case 1**: You have a cluster in AWS, one in GCP, and one on-prem.
*   **Case 2**: You want to query across all of them from **one single Grafana dashboard**.
*   **Case 3**: You want "Global View" without shipping and indexing every single data point in real-time (saving bandwidth).

---

## 7. Remote Storage Performance Checklist
If you use **Remote Write**, pay attention to these local Prometheus flags:

*   `--storage.tsdb.wal-compression`: Compresses the WAL, reducing the data sent over the wire.
*   `remote_write.queue_config`: 
    *   `capacity`: Total samples to keep in memory before dropping.
    *   `max_shards`: How many parallel connections to Cortex/Thanos to open (scale this for high load!).
*   `remote_write.metadata_config`: Sends label metadata so the remote end knows what `cpu_usage` actually is.