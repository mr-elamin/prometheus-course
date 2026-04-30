# OpenTelemetry (OTel): The Universal Adapter

### 1. The Big Shift: Prometheus is now PUSH-capable
For years, the rule was: **"Prometheus is pull-only."** 
With the introduction of the **OTLP Receiver**, this has changed. 

*   **Native OTLP Ingestion**: Prometheus now has a built-in endpoint that can **receive** metrics pushed directly to it.
*   **The Flag**: You must enable it via `--web.enable-otlp-receiver`.
*   **The Endpoint**: Prometheus listens at `http://<PROMETHEUS_IP>:9090/api/v1/otlp/v1/metrics`.

---

### 2. The OTel Collector: Two Ways to Talk to Prometheus

You asked: *"What's the use of the collector if Prometheus can scrape directly?"*
The OTel Collector can sit between your App and Prometheus in two different ways:

#### A. The "Bridge" Mode (Pull)
1.  **OTel Receive**: Collector scrapes your app (or receives OTLP push).
2.  **OTel Process**: Collector adds labels (e.g., `cluster_id`).
3.  **OTel Export**: Collector exposes a `/metrics` page.
4.  **Prometheus**: Scrapes the Collector.
*   **Why?** Use this if you want the Collector to "clean up" or "enrich" data before Prometheus sees it.

#### B. The "Native OTLP" Mode (Push)
1.  **App**: Pushes OTLP data to the Collector.
2.  **OTel Process**: Collector batches and filters the data.
3.  **OTel Export**: Collector **pushes** data to Prometheus via the new `/api/v1/otlp` endpoint.
*   **Why?** This is much more efficient than scraping in huge environments. It uses the **OTLP Protocol (Protobuf over HTTP/gRPC)**, which is much faster than the text-based `/metrics` format.

---

### 3. Key Concepts for SREs: `target_info` and Identifying Labels

When you push data to Prometheus via OTLP, how does Prometheus know which "job" or "instance" it belongs to?

*   **The Conversion**: OTel uses **Resource Attributes** (e.g., `service.name`). Prometheus automatically converts these into the labels we know:
    *   `service.name` → `job`
    *   `service.instance.id` → `instance`
*   **`target_info` metric**: For any OTel attribute that isn't promoted to a label (like `k8s.cluster.name`), Prometheus stores it in a special "shadow metric" called `target_info`.
*   **Querying**: To use these "hidden" attributes in a graph, you join your metric with `target_info` using the `info()` function:
    ```promql
    info(rate(http_requests_total[5m]), {k8s_cluster_name="prod-1"})
    ```

---

### 4. Important Feature Flags for OTel
To make Prometheus behave like a modern OTel backend, add these flags:
- `--web.enable-otlp-receiver`: Enables the push endpoint.
- `--feature-flags=otlp-deltatocumulative`: Allows Prometheus to handle "Delta" metrics (common in StatsD/OTel) by converting them into standard Prometheus "Counters."
- `--enable-feature=promql-experimental-functions`: Enables the `info()` function for easy metadata joining.

### 5. Identifying Attributes: The "Job" and "Instance" Magic
When pushing metrics via OTLP, Prometheus needs to know which logical "service" and "physical instance" the data belongs to.

*   **How it maps**:
    *   `OTEL_SERVICE_NAME` $\rightarrow$ becomes the **`job`** label in Prometheus.
    *   `OTEL_RESOURCE_ATTRIBUTES="service.instance.id=$(uuidgen)"` $\rightarrow$ becomes the **`instance`** label in Prometheus.

*   **Is it necessary to set these manually?**
    *   **In short: NO, if you use a modern Collector.**
    *   **The "Zero-Config" Developer**: Newer OTel libraries can guess the service name based on the process name, and the OTel Collector's `k8sattributes` processor can automatically detect the Pod Name (via IP) and use it as the `instance` ID.
    *   **Best Practice**: SREs still recommend explicitly setting `export OTEL_SERVICE_NAME="my-app"`. This prevents "ugly" or "guessed" names like `python-app-123` and ensures your Prometheus `job` labels are clean and consistent across your dashboards.

*   **SRE Tip**: These are called **Identifying Attributes**. If you don't set them and the Collector cannot detect them, Prometheus might fall back to using the source IP, which is useless in Kubernetes where Pod IPs change constantly.

---

### 6. OTel in Kubernetes (Automatic Detection)
You asked: *"How it will handle the pods? Is it automatic?"*

In a Kubernetes environment, we use **Processors** inside the OTel Collector to do the work so the App doesn't have to:

1.  **The `k8sattributes` Processor**: 
    - The Collector talks to the **Kubernetes API**.
    - When a Pod pushes metrics to the Collector, the Collector "sees" the IP address.
    - It looks up the IP in the K8s API and automatically attaches: 
        - `k8s.pod.name`
        - `k8s.namespace.name`
        - `k8s.container.name`
    - **Result**: Your developer doesn't have to configure anything; the SRE configures the Collector to "enrich" the data.

2.  **Handling "Node Scaping" (The Node Exporter replacement)**:
    - You deploy the OTel Collector as a **DaemonSet** (one per node).
    - It uses the `hostmetrics` receiver to read the kernel stats.
    - It uses the `k8sattributes` processor to tag those stats with the `node.name`.

### 7. The Workflow Summary
*   **App**: Instrumented with OTel SDK. Pushes to `localhost:4317` (The Collector).
*   **Collector**: 
    - **Receives** from many local Apps.
    - **Enriches** with K8s metadata (Namespace, Pod, Node).
    - **Batches** and **Pushes** via OTLP to the central Prometheus server.
*   **Prometheus**: 
    - Receives the push.
    - Maps `service.name` to `job`.
    - Stores metadata in `target_info`.

### 8. How does a Pod find the right Collector?
You asked: *"In a cluster with many collectors and pods, how does a pod find its local neighbor?"*

The SRE uses the **"HostPort" or "Downward API"** pattern:

1.  **The DaemonSet Pattern**: The Collector runs on every node. We configure it to listen on the Node's IP.
2.  **The Downward API**: In the Kubernetes deployment for your App, we inject the Node's IP as an environment variable:
    ```yaml
    env:
      - name: STATUS_HOST_IP
        valueFrom:
          fieldRef:
            fieldPath: status.hostIP
    ```
3.  **The Library Config**: We then tell the OTel library to push to that IP:
    `export OTEL_EXPORTER_OTLP_ENDPOINT="http://$(STATUS_HOST_IP):4317"`
4.  **Why this is better**: The pod doesn't go through a "Service" (which might load-balance it to a collector on a different node). It talks directly to the local collector on the same physical metal. This is extremely fast and low-latency.

---

### 8. The Distributed Push Architecture
*   **Each Node**: Has 1 Collector (DaemonSet).
*   **Inside Node**: 5 Pods push to that 1 local Collector.
*   **Across Cluster**: 100 Collectors all batch their data and push to **1 central Prometheus**.
*   **Conclusion**: Instead of Prometheus handling 500 scrape connections, it only handles 100 push connections. This is how OTel scales to massive clusters.
