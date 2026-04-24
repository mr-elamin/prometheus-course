# Lab 14.0: Blackbox Monitoring Fundamentals

## What is Blackbox Monitoring?
Blackbox monitoring is the practice of monitoring a system from the **outside**.
- **Whitebox**: Inside-out. (CPU, RAM, Internal Logs, Application Metrics).
- **Blackbox**: Outside-in. (Is the website up? Is the DNS resolving? Is the SSL certificate valid?).

### The Blackbox Exporter
A specialized exporter that performs "Probes" on behalf of Prometheus. It handles:
1. **HTTP/S**: Checks status codes, redirects, and content.
2. **DNS**: Checks query results and response times.
3. **TCP**: Checks if a port is open (handshake).
4. **ICMP**: Standard Ping checks.

---

## 💡 The "Magic" Architecture (Exam Critical)
The Blackbox Exporter is unique. Unlike Node Exporter (where 1 target = 1 instance), the Blackbox Exporter acts as a **Proxy**.

### The Problem
Prometheus wants to probe `google.com`. But `google.com` doesn't have a `/metrics` page. 

### The Solution: The Relabeling Dance
Prometheus discovers the target (`google.com`), but then redirects the request to the **Blackbox Exporter**, passing the target as a parameter.

**The 3-Step Relabeling Process (Memorize for Exam):**
1. **Move Target to Parameter**: Move the real address (`google.com`) into `__param_target`.
2. **Preserve Instance Name**: Copy `__param_target` to `instance` (so your graphs look nice).
3. **Change Scrape Address**: Change `__address__` to the address of the **Blackbox Exporter** (e.g., `bb-exporter:9115`).

---

## 🛠️ Configuration Example

### 1. `blackbox.yml` (The Exporter Config)
Defines **Modules**. A module tells the exporter *how* to probe.
```yaml
modules:
  http_2xx:
    prober: http
    timeout: 5s
    http:
      valid_status_codes: [200]
      method: GET
```

### 2. `prometheus.yml` (The Scraper Config)
```yaml
scrape_configs:
  - job_name: 'blackbox'
    metrics_path: /probe
    params:
      module: [http_2xx] # Tells bb-exporter which module to use
    static_configs:
      - targets:
        - http://prometheus.io
    relabel_configs:
      - source_labels: [__address__]
        target_label: __param_target
      - source_labels: [__param_target]
        target_label: instance
      - target_label: __address__
        replacement: bb-exporter:9115 # Send the request HERE
```

---

## 🔍 Key Blackbox Metrics
| Metric | Meaning |
| :--- | :--- |
| `probe_success` | **0** (Fail) or **1** (Success). The most important metric. |
| `probe_duration_seconds` | How long the probe took. |
| `probe_http_status_code` | e.g. 200, 404, 500. |
| `probe_ssl_earliest_cert_expiry` | Unix timestamp of when the SSL cert expires. |

### Exam Calculation: SSL Expiry Alert
To find out how many days until a certificate expires:
`target_expr: (probe_ssl_earliest_cert_expiry - time()) / 86400`

probe_ssl_earliest_cert_expiry - time() this return how many seconds reaminig for the certificate to expire / deviding by seconds in one day 86400 will give the reminig days