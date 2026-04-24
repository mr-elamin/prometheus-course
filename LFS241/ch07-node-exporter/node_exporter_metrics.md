# Node Exporter: Deep Dive into System Metrics

This guide explains the physical vs. logical cores, CPU modes, and how to monitor RAM, Disk, and Network using the Node Exporter.

---

## 1. Physical vs. Logical Cores (The "32 Cores" Mystery)

When you see **32 cores** in Prometheus, it usually means your physical CPU is using **Hyper-Threading**.

- **Physical Core:** An actual, independent "brain" inside your CPU chip. If you have 16 physical cores, you have 16 separate hardware units.
- **Logical Core (Thread):** Modern CPUs can trick the Operating System into thinking they have **double** the cores. One physical core can work on two tasks at once by "threading" them.
- **Your System:** You likely have **16 Physical Cores**, but because of Hyper-Threading, WSL/Windows sees **32 Logical Cores**.

### Why it matters for Prometheus:
Prometheus counts **Logical Cores**. If you use 100% of 16 logical cores, your `rate(...)` calculation will be `16.0`. If you use 100% of all 32, it will be `32.0`.

---

## 2. Advanced CPU Modes Recap

| Mode | Type | Simple Explanation |
| :--- | :--- | :--- |
| **`user`** | Counter | Time spent running your apps (VS Code, Chrome, Scripts). |
| **`system`** | Counter | Time spent by the Linux Kernel (Managing files, memory). |
| **`idle`** | Counter | Time spent doing absolutely nothing (Resting). |
| **`nice`** | Counter | Time spent on **Low Priority** background tasks. |
| **`iowait`** | Counter | CPU is waiting for a **Slow Disk** or Network to finish. |
| **`irq`** | Counter | **Emergency Interrupt** from hardware (Data hit the network card). |
| **`softirq`** | Counter | The **Background Work** following an `irq` (Processing a packet). |
| **`steal`** | Counter | Time your VM (WSL) wanted to run, but **Windows** wouldn't let it. |

---

## 3. Monitoring Memory (RAM)

In Linux, "Free RAM" is a bit of a lie. Linux uses "Available" RAM for **Buffers** and **Cache** to make the computer faster. 

### The Memory Calculation Pattern
There are two ways to look at memory. One is manual addition, and the other is using the kernel's shortcut.

**Query A: Manual Addition (Classic Exam Pattern)**
```promql
(node_memory_Buffers_bytes + node_memory_MemFree_bytes + node_memory_Cached_bytes) / 1024^3
```
*   **Use Case:** This manually adds up the three "unused" buckets of RAM.
*   **Result:** The total amount of GiB that isn't actively held by applications.

**Query B: Technical available (Best Practice)**
```promql
node_memory_MemAvailable_bytes / 1024^3
```
*   **The Difference:** `Available` is a metric calculated by the Linux Kernel itself. It is smarter than Query A because it knows exactly how much `Cached` memory it can *actually* throw away without crashing the system.
*   **Warning:** Do **NOT** add `MemAvailable` + `MemFree`. `MemAvailable` **already includes** `MemFree`, `Buffers`, and `Cached`. If you add them all together, you are double-counting and your result will look twice as big as your actual RAM!

---

## 4. CPU Percentage & Matching Logic

### Query 1: The "Many-to-One" Percentage Breakdown
```promql
(sum by (mode)(rate(node_cpu_seconds_total[1m])) / ignoring (mode) group_left sum (rate(node_cpu_seconds_total[1m]))) * 100
```
*   **Goal:** See what percentage of total CPU capacity each mode (User, System, Idle) is using.
*   **Logic:**
    1.  `sum by (mode)`: Calculates many rows (one for each mode).
    2.  `sum (...)`: Calculates one single row (total capacity).
    3.  `ignoring (mode)`: Tells Prometheus to ignore the "mode" label so it can find a match between the "many" rows and the "one" total row.
    4.  `group_left`: Tells Prometheus that the **Left** side has many rows and the **Right** side has only one. This ensures the Result keeps the `mode` label.

### Query 2: The "32 Cores" Static Shortcut
```promql
(sum by (mode) (rate(node_cpu_seconds_total{job="node"}[5m]))) / 32 * 100
```
*   **Goal:** A simplified way to get percentage if you **know** exactly how many cores you have.
*   **Logic:** Since you have 32 cores, your total capacity is `32.0` core-seconds per second. Dividing by 32 turns that capacity into a `0.0` to `1.0` range, then multiplying by 100 makes it a percentage.
*   **Pros:** Very fast and easy to read.
*   **Cons:** If you add more CPUs to your server later, this query becomes wrong! (Query 1 is safer because it calculates the total automatically).

---

## 5. The "Ghost Change" & Scrape Gaps

### The Problem: `changes()` or `resets()` returning huge numbers
You might see `changes(node_boot_time_seconds[1d])` return `150` even if you never rebooted. This is the **Ghost Change** problem.

*   **Cause:** Scrape Failures (Gaps).
*   **Explanation:** If your PC goes to sleep or the network drops for 1 minute, Prometheus loses the signal. 
*   **The "Recovery" Event:** When the signal comes back, Prometheus sees a "new" value appearing in a series that was previously "stale" (missing). 
*   **The Result:** Prometheus functions like `changes()`, `resets()`, and `increase()` often count the "return from a gap" as a change/reset.

## 6. System Health & Clock Drift

### Node Time vs. Boot Time
- **`node_boot_time_seconds`**: The **Birth Certificate**. The Unix timestamp of when the kernel started. It is a static gauge that only changes on reboot.
- **`node_time_seconds`**: The **Wristwatch**. The current internal clock of the server. It increases by 1 every second.

### Detecting Clock Drift (The Formula)
```promql
node_time_seconds - timestamp(node_time_seconds)
```

**How it works technically:**
1.  **`node_time_seconds` (The Value)**: This is the actual **value** scraped from the exporter. It represents what the node *thinks* the time is.
2.  **`timestamp(...)` (The Key)**: In the Prometheus TSDB, every sample is a pair: `(Timestamp, Value)`. The `timestamp()` function ignores the value and returns the **TSDB Key** (the exact time Prometheus performed the scrape).

**The Logic:**
- If the Node's "Wristwatch" value matches the Prometheus "Global Clock" key, the result is **0**.
- If the result is **Positive (e.g., +45)**: The Node's clock is "Fast" (living in the future).
- If the result is **Negative (e.g., -30)**: The Node's clock is "Slow" (lagging behind).

**PCA Exam Tip:** Why do we care? If the drift is > 5 minutes, Prometheus might mark the data as "stale" or "from the future," and it will disappear from your graphs! NTP monitoring is critical for data integrity.


