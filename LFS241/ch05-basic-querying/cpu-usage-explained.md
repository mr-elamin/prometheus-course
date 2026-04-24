# CPU Usage Metrics: From Seconds to Percentages

When you look at `node_cpu_seconds_total` or `demo_cpu_usage_seconds_total`, you see large, ever-increasing numbers. This is because **CPU usage is not a percentage in raw form—it is a Counter of time.**

---

## 1. What are "CPU Seconds"?

Most people think of CPU usage as **70%**. But for a computer, it's actually:
> "In the last 1 second, the CPU spent **0.7 seconds** working on your code."

The metric `node_cpu_seconds_total` counts how many **seconds** the CPU has spent in a specific mode (user, system, idle) since the system started.

| Mode | Meaning | Example Value |
| :--- | :--- | :---: |
| **`idle`** | The CPU was doing nothing (resting). | 77263.10 |
| **`system`** | The CPU was doing OS kernel work. | 30944.18 |
| **`user`** | The CPU was running your applications. | 46322.31 |

**If you add them up:**
$Total = Idle + System + User = 154,529 \text{ seconds}$.
This total represents the **Total Uptime** of that CPU core.

---

## 2. Why is it a Counter and not a Gauge?

If Prometheus only sent the "Current %", it would be a **Gauge**. But Gauges are dangerous for CPU because:
1.  **Sampling Error:** If the CPU spikes to 100% for 2 seconds and then drops to 0%, and Prometheus scrapes at second 3, it sees 0% and **misses the spike entirely**.
2.  **Accuracy:** By using a **Counter**, Prometheus tracks *every second used*. Even if the scrape is late, the counter will reflect the work done during that gap.

---

## 3. How to calculate Percentage (%)

To get the percentage, we use the `rate()` function. `rate()` answers the question: **"How many CPU-seconds were used, per every 1 real-second?"**

### The Basic Query:
```promql
rate(demo_cpu_usage_seconds_total[5m])
```

**What the result means:**
- If the result is **`0.7`**: Your CPU is used **70%** (0.7 seconds of work per 1 second of time).
- If the result is **`1.0`**: Your CPU is at **100%** capacity.
- If the result is **`0.05`**: Your CPU is at **5%** usage.

### Multi-Core Systems:
If you have a 4-core machine and you sum the rate:
```promql
sum(rate(node_cpu_seconds_total[5m])) by (instance)
```
The result could be **`4.0`**. This means **400%** usage (all 4 cores are fully busy). To get a 0-100% scale for the whole machine, you divide by the number of cores:
```promql
sum(rate(node_cpu_seconds_total[5m])) by (instance) / count(node_cpu_guest_seconds_total) by (instance)
```

### Multi-Core Scaling: Why is my rate > 1.0?

Prometheus counts the total seconds worked by **all** available CPUs combined.

If you see a rate of **`1.99`** for `mode="idle"`, but your `demo_num_cpus` is **`4`**, it means:
1.  **Total Capacity:** Your machine has 4.0 seconds of CPU time available every 1 real second.
2.  **Idle Time:** Only 1.99 seconds of that time is spent resting.
3.  **Busy Time:** The other 2.01 seconds are spent working!

> **Rule of Thumb:**
> - If `rate` $\approx$ `demo_num_cpus` $\rightarrow$ The system is 100% idle.
> - If `rate` $\approx$ `0` $\rightarrow$ The system is 100% busy.

---

## 4. How to get "Working" vs "Idle"

To see the capacity of your machine, you need to subtract the **Idle** from the **Total Capacity**.

### A. The "Working" Rate (Total Used Power)
This query adds up all modes *except* idle (system, user, iowait, etc.):
```promql
sum(rate(demo_cpu_usage_seconds_total{mode!="idle"}[5m])) by (instance)
```
*   **If it returns `2.0` on a 4-core machine**: You are using **50%** of your global power.

### B. The "Percentage Used" (The 0-100% Scale)

**Important:** If you use `sum by (instance)`, you strip away the `job` label. But `demo_num_cpus` still has the `job` label. Because the labels don't match perfectly, Prometheus returns "Empty query result."

**The Fix (Match on instance only):**
```promql
sum by (instance) (rate(demo_cpu_usage_seconds_total{mode!="idle"}[5m])) 
/ on(instance) 
demo_num_cpus
```

**What is happening here?**
1.  **LHS:** `sum by (instance) (...)` $\rightarrow$ Result has only `{instance="d3:8080"}`.
2.  **RHS:** `demo_num_cpus` $\rightarrow$ Result has `{instance="d3:8080", job="demo"}`.
3.  **The Bridge:** `on(instance)` tells Prometheus: "Don't look at the `job` label. Only match if the `instance` is the same."

alternativly
```promql
sum by (instance, job) (rate(demo_cpu_usage_seconds_total{mode!="idle"}[5m])) / demo_num_cpus
```
demo_num_cpu has the labels instance and job that match what we sum by in the rightside instance and job also.

---

## 5. Summary Reference

| Raw Counter Value | Meaning |
| :--- | :--- |
| **Increase** | Work was done. |
| **Flat line** | The server is shut down or frozen. |
| **`rate` result = 1.0** | 1 Core is 100% utilized. |
| **`rate` result = 0.01** | 1 Core is 1% utilized. |

### The Formula to Remember:
> **$\text{Percentage Usage} = \text{rate of change of CPU Seconds}$**
