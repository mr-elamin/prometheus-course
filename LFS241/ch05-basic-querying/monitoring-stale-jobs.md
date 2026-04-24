# Monitoring Job Latency: The "Last Success" Pattern

One of the most common monitoring tasks is ensuring a batch job (like a database backup or a cleanup script) has finished recently. 

The query provided:
`max by (instance) (time() - demo_batch_last_success_timestamp_seconds{job="demo"} > 60)`

...is a powerful way to detect **stale data** or **stuck jobs**. Let's break it down piece by piece.

---

## 1. The Building Blocks

### `demo_batch_last_success_timestamp_seconds`
This is a **Unix Timestamp** (the number of seconds since January 1st, 1970). 
- If the job finished successfully right now, this value would be something like `1740730000`.
- If it finished 1 hour ago, this number is "frozen" at that old time.

### `time()`
This is a special PromQL function that returns the **current Unix timestamp**. It is a "moving target" that always represents "now."

---

## 2. The Step-by-Step Math

### Step 1: Calculate the Age (`time() - metric`)
When you subtract the "Last Success Time" from the "Current Time," you get the **Age** (how many seconds have passed since the job last worked).

> **Formula:** $\text{Now} - \text{Last Success} = \text{Seconds since success}$
>
> **Example:** $1000 (\text{now}) - 950 (\text{success}) = 50 \text{ seconds ago}.$

### Step 2: The Filter (`> 60`)
We only care about jobs that are "late." By adding `> 60`, Prometheus will **hide** any job that finished in the last minute. This prevents the table from being cluttered with healthy jobs.

### Step 3: The Aggregator (`max by (instance)`)
If a single instance is running multiple batch jobs, `max` ensures we see the "worst-case scenario" (the oldest one). It strips away other labels to keep the table clean.

---

## 3. Why Use a Table for this?

While a **Time Series Graph** shows you history, a **Table** is better for "Instant" status.

| Instance | Value (Age in Seconds) |
| :--- | :--- |
| `d1:8080` | 125 |
| `d3:8080` | 78 |

In Grafana, setting the query to **"Instant"** means Prometheus only evaluates the very last second. It's like a "Live Leaderboard" of failing jobs.

---

## 4. Grafana Transformation Logic

The instructions say to use **"Filter fields by name"** to hide the "Time" column.

**Why?**
In an **Instant Query**, every result has a timestamp (the moment you ran the query). Since every single row would have the exact same time (e.g., "12:00:00"), seeing a "Time" column in the table is useless and takes up space. Hiding it makes the table look like a simple report.

---

## 5. Summary Table

| Part | Function | Purpose |
| :--- | :--- | :--- |
| **`time()`** | Current Time | The baseline for "Now." |
| **`-`** | Subtraction | Finds the **Duration** of the gap. |
| **`> 60`** | Threshold | Converts a metric into an **Alert/Status**. |
| **`Instant`** | Query Type | Shows only the **Current** state. |

**Pro-Tip:** If you see "No Data" in your table, it's actually **Good News!** It means every single job has completed successfully in the last 60 seconds.
