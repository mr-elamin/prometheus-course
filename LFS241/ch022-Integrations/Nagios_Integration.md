# Alerting from Nagios using Prometheus

### 1. The Strategy: "Hybrid Alerting"
If your company uses **Nagios**, **Icinga**, or **Zabbix**, you might not be ready to switch to Prometheus Alertmanager. You can keep your existing dashboard but use Prometheus as the "Sensor."

### 2. How it works: `check_prometheus`
There is a plugin called `check_prometheus` (usually written in Go or Python). Instead of Nagios checking a disk locally, it executes a "Check" by hitting the Prometheus API.

#### Step-by-Step Logic:
1.  **Nagios Schedule**: Every 5 minutes, Nagios runs a command.
2.  **Plugin Execution**: The command is: 
    ```bash
    ./check_prometheus -H http://prometheus:9090 -q "100 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes) * 100" -w 80 -c 90
    ```
3.  **PromQL Evaluation**: The plugin sends that query to Prometheus.
4.  **Threshold Mapping**:
    *   If result `< 80`: Return `0` (OK) to Nagios.
    *   If result `> 80`: Return `1` (WARNING) to Nagios.
    *   If result `> 90`: Return `2` (CRITICAL) to Nagios.
5.  **Nagios Action**: Nagios sends the email/page based on its existing contact groups.

### 3. Why do this?
*   **Gradual Migration**: You don't have to train the whole Ops team on Alertmanager on Day 1.
*   **Rich Data**: Nagios checks are usually "Instant." By using Prometheus, Nagios can alert on **Trends** (e.g., "Alert if disk will be full in 4 hours" using `predict_linear`).
*   **Consolidation**: You can use one Prometheus server to provide data for hundreds of Nagios checks, reducing the load on your monitored servers.
