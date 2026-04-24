# Prometheus TSDB: The LOCK File & ACID

## 1. The LOCK File: "One Master Only"
The `lock` file in the `/prometheus` directory is **NOT** related to individual user queries. 

*   **Its Purpose**: To prevent two different **Prometheus Server Processes** from trying to write to the same disk directory at the same time.
*   **Location**: Always on **Disk** (in the root of your storage folder).
*   **Behavior**:
    1.  When Prometheus starts, it creates the `lock` file and writes its **PID (Process ID)** into it.
    2.  It keeps this file **open and locked** for the entire time the server is running.
    3.  If you try to start a second Prometheus instance using the same folder, the second one will fail immediately with an error: *"lock file already held by another process"*.
    4.  When Prometheus shuts down cleanly, it deletes the `lock` file.

### Does it lock queries?
**NO.** Prometheus is designed for **High Concurrency** for queries. 
*   Thousands of users can query the database at the exact same time. 
*   Queries only **READ** the data. Multiple readers are safe. 
*   The `lock` file only prevents multiple **WRITERS** (multiple server processes).

---

## 2. Is the LOCK file part of ACID?
Yes, it specifically supports **I - Isolation**.

*   **Isolation** means that different processes shouldn't interfere with each other's data-level consistency.
*   If two Prometheus servers tried to compact the same block at the same time, they would corrupt the `index` and `chunks`. The `lock` file ensures only one "manager" (the server) is in charge of the data.

---

## 3. Revised ACID Summary for Prometheus
Prometheus is not a "full" SQL database, but it uses ACID principles via the WAL and the LOCK file:

| Property | Component | How it works in Prometheus |
| :--- | :--- | :--- |
| **A** - Atomicity | **WAL** | A sample is either written to the WAL or it isn't. You never get "half a sample." |
| **C** - Consistency | **Compaction** | Ensures data follows the TSDB block structure (2h, 6h, etc.). |
| **I** - Isolation | **LOCK File** | Prevents two server processes from corrupting the same storage directory. |
| **D** - Durability | **WAL** | Once the WAL is on disk, your data is safe from power loss. |

---

## 4. What happens if the LOCK file stays after a crash?
If your server crashes (Kernel panic or Power cut), Prometheus doesn't have time to delete the `lock` file.
1.  On the next boot, Prometheus sees the `lock` file.
2.  It checks if the **PID** inside that file is still running.
3.  If the process is gone, Prometheus knows it was a crash. It ignores the old lock, takes control, and begins **WAL Replay** to recover any missing data.

### Troubleshooting Tip:
If you ever see `flock: resource temporarily unavailable`, it means another Prometheus process is already running and "holding" that folder. Never try to force-delete the lock file if Prometheus is actually running!

---

## 5. The `queries.active` File: The "Black Box" Recorder
If the **`lock`** file protects the database from other processes, the **`queries.active`** file protects the database from **expensive queries**.

### What is it?
It is a dynamic "Log of Intent." 
*   **Location**: Inside your storage directory (e.g., `/prometheus/queries.active`).
*   **Behavior**: 
    1.  When a user starts a query, Prometheus writes the query string (e.g., `count({__name__=~".+"})`) into this file.
    2.  When the query finishes, it is removed from the file.
*   **The "OOM" Scenario (Out of Memory)**: 
    If a user runs a "Metric Bomb" query (like `sum({__name__=~".*"})` over 1 year), the server might run out of RAM and **Crash (OOM Kill)**.

### The Restart Forensics:
When Prometheus restarts after an OOM crash:
1.  It reads `queries.active`.
2.  It finds the queries that were running but never finished.
3.  **The Log Evidence**: It prints these queries to the standard log with a message like:
    `"Last set of active queries..."`
    This allows the SRE to identify exactly which dashboard or user killed the server.

### Example Case:
*   **Query**: `topk(100, rate(container_cpu_usage_seconds_total[1y]))`
*   **Crash**: Prometheus hits 16GB RAM limit and dies.
*   **Restart**: Prometheus checks `queries.active`, sees that query, and logs it.
*   **Action**: You now know to optimize that specific recording rule or restrict that user's access.

---

## 6. Summary Table: Local Storage Operational Files
| File | Role | Persistence | Purpose |
| :--- | :--- | :--- | :--- |
| **`lock`** | Writing | Active Only | Prevents data corruption by multiple servers. |
| **`queries.active`** | Querying | Active Only | Identifies "Killer Queries" after a crash. |
| **`wal/`** | Data Safety | Permanent | Recovers samples lost in a crash (The ACID "D"). |
| **`meta.json`** | Metadata | Permanent | Tells the server what time range a block covers. |