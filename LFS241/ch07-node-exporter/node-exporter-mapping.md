# Node Exporter Metrics & OS Comparison Guide

This guide links Prometheus Node Exporter metrics to standard Linux CLI commands. Essential for the PCA exam and real-world troubleshooting.

---

## 1. CPU Usage
Track CPU seconds used since boot per core (`cpu`) and per `mode`.

| Metric | PromQL Pattern | Linux Command |
| :--- | :--- | :--- |
| **`node_cpu_seconds_total`** | `sum by (mode) (rate(node_cpu_seconds_total[1m]))` | `top` or `htop` |

**Usage Example:**
*   **Total CPU Usage (%)**:
    `100 - (avg by(instance) (rate(node_cpu_seconds_total{mode="idle"}[1m])) * 100)`
*   **Filter out Idle**:
    `sum without(cpu) (rate(node_cpu_seconds_total{mode!="idle"}[1m]))`

---

## 2. Memory Usage
Memory metrics are exported in **Bytes**. 

| OS Concept | PromQL Metric | `free -h` Column |
| :--- | :--- | :--- |
| **Total RAM** | `node_memory_MemTotal_bytes` | `total` |
| **Free RAM** | `node_memory_MemFree_bytes` | `free` |
| **Buffer/Cache**| `node_memory_Buffers_bytes + node_memory_Cached_bytes` | `buff/cache` |
| **Available** | `node_memory_MemAvailable_bytes` | `available` |

**Manual Comparison:**
1.  Run `free -b` (bytes).
2.  Compare `available` column with `node_memory_MemAvailable_bytes`.
3.  **Calculator for GiB:** `node_memory_MemAvailable_bytes / 1024^3`

---

## 3. Filesystem & Disk
Track space, inodes, and I/O performance.

| Goal | PromQL Metric | Linux Command |
| :--- | :--- | :--- |
| **Free Space** | `node_filesystem_free_bytes` | `df -h` |
| **Total Size** | `node_filesystem_size_bytes` | `df -h` |
| **Usage %** | `(1 - node_filesystem_avail_bytes / node_filesystem_size_bytes) * 100` | `df` |
| **Disk Writes** | `rate(node_disk_written_bytes_total[1m])` | `iostat` |

---

## 4. Network Traffic
Track bandwidth per interface (`device`).

| Goal | PromQL Metric | Linux Command |
| :--- | :--- | :--- |
| **Receive (In)** | `rate(node_network_receive_bytes_total[1m])` | `ip -s link` |
| **Transmit (Out)**| `rate(node_network_transmit_bytes_total[1m])` | `ip -s link` |

**Usage:** `sum by (device) (rate(node_network_receive_bytes_total[1m]))`

---

## 5. System State & Uptime
Special metrics for drift and reboots.

| Metric | Usage / PromQL | Goal |
| :--- | :--- | :--- |
| **`node_boot_time_seconds`** | `changes(node_boot_time_seconds[30m]) > 3` | Detect frequent reboots (flapping). |
| **`node_time_seconds`** | `node_time_seconds - timestamp(node_time_seconds)` | Detect **Clock Drift** between node and Prometheus. |
| **`node_load1`** | `node_load1` | 1-minute Load Average (matches `uptime`). |

---

## 6. Important Unit Conversions
*   **Gigabytes (GiB):** `metric / 1024^3`
*   **Megabytes (MiB):** `metric / 1024^2`
*   **Percentage:** `(Part / Total) * 100`

---

### PCA Exam Note:
Prometheus calculates `timestamp()` based on when the **scrape** happened. Comparing it to `node_time_seconds` is the standard way to ensure your servers' clocks are synchronized (NTP check).
