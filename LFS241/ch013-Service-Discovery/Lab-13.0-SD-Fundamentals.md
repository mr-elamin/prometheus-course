# Lab 13.0: Service Discovery Fundamentals

## 1. Why Service Discovery (SD)?
In modern, dynamic environments (Cloud, Kubernetes, Serverless):
*   **IP addresses change** constantly.
*   Instances are created and destroyed automatically (Auto-scaling).
*   **Static Config** (`static_configs`) is impossible to maintain manually.

**Service Discovery** allows Prometheus to talk to a "Source of Truth" (like the Kubernetes API or Consul) to get a live list of where targets currently live.

## 2. Supported SD Mechanisms
Prometheus has built-in support for:
*   **Cloud Providers**: AWS (EC2), GCP (GCE), Azure.
*   **Cluster Schedulers**: Kubernetes, Docker Swarm.
*   **Generic/Generic**: DNS, Consul, Zookeeper.
*   **Custom**: File-based discovery (for anything not natively supported).

---

## 3. The SD Lifecycle
1.  **Discovery**: Prometheus queries the SD source (e.g., "Give me all EC2 instances").
2.  **Metadata Acquisition**: Prometheus pulls extra information (labels) from the source (e.g., `__meta_ec2_public_ip`, `__meta_kubernetes_pod_name`).
3.  **Relabeling**: You use `relabel_configs` to filter the list and convert metadata into permanent labels.
4.  **Provisioning**: Prometheus starts scraping the final list of targets.

---

## 4. Exam Cheat Sheet: SD Key Concepts
| Mechanism | Configuration Key | Typical Use Case |
| :--- | :--- | :--- |
| **Static** | `static_configs` | Bare metal servers, fixed IPs. |
| **Consul** | `consul_sd_configs` | Multi-cloud service mesh. |
| **Kubernetes** | `kubernetes_sd_configs` | Pods, Nodes, Services in K8s. |
| **File** | `file_sd_configs` | Custom internal tools or legacy systems. |

**Key Benefit**: Prometheus automatically starts scraping New instances and stops scraping Dead instances without a restart.
