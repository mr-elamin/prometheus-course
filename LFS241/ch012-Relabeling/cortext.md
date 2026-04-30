# Cortex: Advanced Concepts and Configuration

### 1. Where do I run PromQL?
The Cortex Admin UI (at `http://localhost:9007`) is strictly for monitoring the cluster's internal state. 

*   **You CANNOT run queries here**: As you can see from the available endpoints (Ring Status, HA Tracker, Memberlist), there is no "Graph" or "Query" tab.
*   **Why?**: Cortex was designed as a "headless" database. It expects a frontend like Grafana or a standard Prometheus server to handle the user interface.

To run PromQL queries against your Cortex data, you must use one of these two verified methods:
*   **Via Prometheus-A**: Use the Prometheus UI (port 9090). It uses `remote_read` to fetch the data from Cortex and display it in the standard Prometheus graph view.
*   **Via Grafana**: Connect Grafana to Cortex as a datasource.

### 2. Multi-tenancy: The `X-Scope-OrgID` Header
Cortex does **not** differentiate between tenants using labels in the data. Instead, it uses a **Native HTTP Header**: `X-Scope-OrgID`.

*   **How it works**: Every time a request (Write or Read) hits Cortex, it looks for that header. 
*   **Isolation**: If Prometheus-A sends data with `X-Scope-OrgID: tenant-a`, Cortex stores that data in a completely isolated logical partition. When a user queries with `X-Scope-OrgID: tenant-b`, Cortex guarantees they will **never** see `tenant-a`'s data, even if the metric names are identical.
*   **Query Limitations**: Because of this header requirement, you **cannot** use the standard **Cortex Query UI** (the raw /graph page on port 9009) to query a specific tenant.
    *   **Why?**: The standard Prometheus UI code (which is embedded inside Cortex for querying) does not have a way to inject custom HTTP headers like `X-Scope-OrgID`. 
    *   **The Difference**: 
        *   **Standard Cortex Query UI (Port 9009/9007)**: Fails because it's a direct browser-to-Cortex connection without headers.
        *   **Prometheus-A UI (Port 9090)**: Works because the **server binary** (Prometheus) handles the `remote_read` headers for you.
    *   To query a specific tenant directly against the Cortex API, you **must** use an API client (like `curl`) or a tool like **Grafana** where you can manually set the header.
    *   **Port Mapping**: In this lab, Docker maps host port **9007** to Cortex port **9009**.
    *   **Prefix**: Cortex serves the Prometheus-compatible API under the `/prometheus` prefix.
    *   Example API Query: `curl -H "X-Scope-OrgID: tenant-a" "http://localhost:9007/prometheus/api/v1/query?query=up"`

#### 2.1 Complex API Examples (Tested)
When using `curl`, always use `-G` and `--data-urlencode` to handle special characters like `{}` or `~` in your PromQL queries.

*   **Query specific labels (`job='demo'`)**:
    ```bash
    curl -s -G -H "X-Scope-OrgID: tenant-a" \
      "http://localhost:9007/prometheus/api/v1/query" \
      --data-urlencode "query=up{job='demo'}[5m]" | jq .
    ```

*   **List all series matching a pattern (`match[]`)**:
    ```bash
    curl -s -G -H "X-Scope-OrgID: tenant-a" \
      "http://localhost:9007/prometheus/api/v1/series" \
      --data-urlencode "match[]={job='demo'}"
    ```

*   **Aggregations and Regex Matchers**:
    ```bash
    curl -s -G -H "X-Scope-OrgID: tenant-a" \
      "http://localhost:9007/prometheus/api/v1/query" \
      --data-urlencode "query=count(up{job=~'demo|cadvisor'})"
    ```

*   **Range Queries (Last 5 minutes)**:
    ```bash
    curl -G -H "X-Scope-OrgID: tenant-a" \
      "http://localhost:9007/prometheus/api/v1/query" \
      --data-urlencode "query=rate(node_cpu_seconds_total[5m])"
    ```

### 3. Scaling & Deduplication (HA Tracker)
You asked about `prometheus-a` and `prometheus-b` sending the same data:
*   **The HA Tracker**: In your UI list, you see `/distributor/ha_tracker`. Cortex has a built-in deduplicator. 
*   **Election**: If both Prom-A and Prom-B send the same data, the Cortex **Distributor** uses a leader-election (via a "Ring") to decide which one is the "active" replica. It accepts data from the leader and drops the samples from the other one. This prevents your graphs from showing double the actual values.

### 4. How to configure Grafana for Multi-tenancy?
In Grafana, you add a standard **Prometheus** data source, but you must configure the headers:

1.  **URL**: `http://cortex:9009/prometheus` (or `http://localhost:9007/prometheus` if outside Docker).
2.  **Custom HTTP Headers**: Add a header:
    *   **Header**: `X-Scope-OrgID`
    *   **Value**: `tenant-a` (or whatever the tenant name is).
3.  **Separate Dashboards**: If you have 10 tenants, you create **10 Data Sources** in Grafana, each with a different `X-Scope-OrgID` header. Tenant A's dashboard uses "Data Source A," and they can only see their own data.

### 5. Does `remote_read` merge data?
Yes. When you run a query in Prometheus with `remote_read` enabled:
1.  Prometheus executes the query against its **Local TSDB** (recent data).
2.  Prometheus sends the same query to **Cortex** (long-term data).
3.  Prometheus receives both sets of results, **deduplicates** them (based on timestamps), and presents a single continuous line to you.

#### 5.1 Demo: Proving Remote Read (The "Wipe" Test)
To prove that Prometheus is reading from Cortex, we can simulate a total loss of local storage:

1.  **Wipe Local Prometheus Data**:
    ```bash
    # Stop the container and remove its local volume
    docker compose stop prometheus-a
    docker volume rm prometheus_prometheus_a_data

    # Recreate the container
    docker compose up -d prometheus-a
    ```

2.  **Verify History**:
    *   Open Prometheus UI: `http://localhost:9090`.
    *   Query `up[30m]` to see the range of data retrieved.
    *   Even though the local disk was just deleted, you will see the **last 30 minutes of history**.
    *   **Equivalent curl command**:
        ```bash
        curl -s "http://localhost:9090/api/v1/query" --data-urlencode "query=up[30m]" | jq .
        ```
    *   **Conclusion**: Prometheus successfully used the `remote_read` section in `prometheus-a.yml` to fetch historical data from Cortex.

#### 5.2 The Control Group: Prometheus-B (No Remote Storage)
To highlight the importance of Remote Read, we performed the same wipe on **Prometheus-B** (Port 9092), which is **not** configured to use Cortex:

1.  **Wipe Prometheus-B**:
    ```bash
    docker stop prometheus-b 
    docker rm prometheus-b 
    docker volume rm prometheus_prometheus_b_data
    docker compose up -d prometheus-b
    ```

    *Note: From the perspective of your Prometheus instance:*
    *   **Push-based (Cortex)**: Prometheus actively **pushes** data out via `remote_write` as soon as it scrapes it. When you query, it also "pushes" a request to Cortex via `remote_read` to fetch what it's missing.
    *   **Pull-based (Thanos Querier)**: Prometheus does nothing proactive. Instead, an external component (Thanos Querier) **pulls** data from Prometheus (via the Sidecar) only when a user asks for a graph. Prometheus remains passive; it doesn't "know" about the long-term storage.

2.  **Verify History**:
    *   **Command**: `curl -s "http://localhost:9092/api/v1/query" --data-urlencode "query=up[30m]" | jq .`
    *   **Result**: The query only returned a few samples (starting from the moment the container was recreated, e.g., `1777025567.239`).
    *   **Observation**: Everything from before the wipe was **lost forever**. This proves that without Cortex/Remote-Storage, your Prometheus is vulnerable to local data loss.

### 6. Communication Protocols (HTTP vs gRPC)
- **Prometheus to Cortex**: Prometheus always uses **HTTP** for `remote_write` and `remote_read`. 
- **Cortex Internal**: Cortex uses **gRPC** for communication between its internal components (e.g., between the Distributor and Ingester). Even in monolithic mode, these calls happen internally over the gRPC port (`9095`).
- **Conflict Note**: Port `9095` in Cortex is an **internal listen port**. The fact that your Prometheus-Cluster-B *exposes* `9095` on your localhost is just a port mapping coincidence; they don't talk to each other over that port.

### 7. Security and Authentication
Cortex itself does not have a "username/password" login for Prometheus. Instead:
- **`auth_enabled: true`**: This turns on the requirement for the `X-Scope-OrgID` header. This is the primary form of "authentication" (who are you?).
- **Network Security**: In production, you would place Cortex behind an Nginx or HAProxy reverse proxy that handles actual SSL/TLS and Basic Auth.

### 8. The "Brain" Location: Who does the math?
This architectural choice depends on **where you point your browser**:

*   **Scenario A: Querying via Prometheus UI (Brain = Prometheus)**
    *   You use `http://localhost:9090`.
    *   Prometheus uses `remote_read` to fetch **raw chunks** from Cortex.
    *   **Prometheus** performs the Rates/Sums/Aggregations.
    *   *Result*: Heavy load on Prometheus; Cortex is just a "dumb" disk.

*   **Scenario B: Querying via Cortex API / Grafana (Brain = Cortex)**
    *   You use `http://localhost:9007/prometheus` (with `X-Scope-OrgID`).
    *   Cortex receives the PromQL string.
    *   **Cortex** (the Query Frontend/Querier components) performs the calculations.
    *   *Result*: High scalability. You can query years of data because Cortex can distribute the work across many pods, leaving your Prometheus server completely untouched.

*   **Scenario C: Thanos (Brain = Thanos Querier)**
    *   You use `http://localhost:10902` (Thanos Query).
    *   **Thanos** pulls raw data from Sidecars and performs the math.
    *   *Result*: Prometheus is protected; Thanos handles the heavy lifting.

