# Lab 12.1: Relabeling in Kubernetes (Target vs. Metric)

In a Kubernetes environment, Prometheus is constantly "Discovering" thousands of pods. Relabeling is the filter that controls which pods we talk to and what data we actually save.

---

## 1. Understanding Kubernetes Metadata Labels
When Prometheus discovers a pod, it translates Kubernetes metadata into "Hidden Labels" (prefixed with `__`).

### The Kubernetes Definition:
```purple-yaml
# A Pod definition in K8s
metadata:
  name: my-app-pod
  labels:
    team: dev
    app: hello-world
```

### The Prometheus Translation (Hidden):
Prometheus sees this pod and automatically generates these metadata labels:
*   `__meta_kubernetes_pod_name="my-app-pod"`
*   **`__meta_kubernetes_pod_label_team="dev"`**  <-- (Prefix: `__meta_kubernetes_pod_label_`)
*   `__meta_kubernetes_pod_label_app="hello-world"`
*   `__address__="10.244.0.5:8080"`

---

## 2. Scenario A: Target Relabeling (The "Filter Gate")
**Goal**: Only scrape pods that belong to the `team: dev`. 
**Why**: Avoid wasting resources scraping pods from teams you don't care about.

### The Config (`relabel_configs`):
```yaml
scrape_configs:
  - job_name: 'kubernetes-pods'
    kubernetes_sd_configs:
      - role: pod
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_label_team]
        regex: 'dev'
        action: keep   # "If team matches 'dev', KEEP it. Otherwise, DROP it."
```

**Evaluation Logic**:
1.  **Look** at `__meta_kubernetes_pod_label_team`.
2.  **Match** it against the value `dev`.
3.  **Result**: If it matches, Prometheus proceeds to the scrape. If it doesn't match, the target is ignored.

---


## 3. Scenario B: Preserving Metadata (The Correct Way)
**Goal**: Permanent storage of a hidden metadata value (like pod name).
**Why**: Prometheus deletes all `__meta_*` labels after the target relabeling phase. If you want to see the `pod_name` in your metrics, you **must** copy it to a normal label in `relabel_configs`.

### The Config (`relabel_configs`):
```yaml
relabel_configs:
  - source_labels: [__meta_kubernetes_pod_name]
    target_label: pod
    action: replace
```

**Evaluation Logic**:
1.  **Target Discovery**: Prometheus finds the pod and attaches `__meta_kubernetes_pod_name`.
2.  **Target Relabeling**: The rule above copies the pod name to a permanent label `pod`.
3.  **Scrape**: Prometheus scrapes the pod, and the `pod` label is now part of every metric.
4.  **Final Result**: When you query the metric, you see `{job="kube", pod="my-app-pod"}`. Without this step, the pod name would be lost forever!

**Note:** If you try to use `__meta_kubernetes_pod_name` in `metric_relabel_configs`, it will NOT work—the label is already gone by then.

---

## 4. Key Differences for the Exam

| Feature | `relabel_configs` | `metric_relabel_configs` |
| :--- | :--- | :--- |
| **When?** | **BEFORE** the scrape (Target Discovery). | **AFTER** the scrape (Sample Storage). |
| **Effect** | Drops entire **targets** (IPs) or copies metadata to permanent labels. | Drops individual **metrics** or changes labels (but only for labels that survived the scrape). |
| **Visibility** | Seen in "Status -> Targets". | Seen in "Graph / Table". |
| **Main Use** | Service Discovery Filtering, metadata preservation. | Cardinatity reduction (dropping `go_` metrics). |
