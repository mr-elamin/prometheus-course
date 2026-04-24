# Lab 11.4: Working with Timestamp Metrics

In Prometheus, we often track **when** something happened (e.g., last backup, last reboot, last success). These are stored as Unix timestamps in the **sample value**, not the timestamp of the scrape itself.

---

## 1. The Raw Timestamp Metric
A timestamp metric (e.g., `demo_batch_last_success_timestamp_seconds`) usually looks like a **staircase** on a graph.
*   **Flat line**: The event hasn't happened again (the value is constant).
*   **Jump (Step Up)**: The event just occurred, and the new "success time" is recorded.

---

## 2. Calculating the "Age" (The Sawtooth Graph)
In the PCA exam, you are often asked to calculate **how long ago** something happened. 

### The Formula:
```promql
time() - demo_batch_last_success_timestamp_seconds{job="demo"}
```

### Explaining the Result:
1.  **`time()`**: This function returns the current Unix time (seconds since 1970).
2.  **Subtraction**: By subtracting the "Last Success" time from the "Now" time, you get the **number of seconds since the success**.
3.  **Visualization**: This creates a **sawtooth graph**:
    *   **Line going up**: Time is passing, and no new success has happened (the age is increasing).
    *   **Drop to 0**: A new success occurred, so the age resets to 0.

---

## 3. Alerts and Thresholds
This logic is most useful for alerting on **stale data** or **failed batch jobs**.

### Example: Alert if a job hasn't succeeded in 1.5 minutes
```promql
# Compare the "age" against a threshold (90 seconds)
time() - demo_batch_last_success_timestamp_seconds{job="demo"} > 1.5 * 60
```

---

## 4. Key Exam Concepts

| Concept | Description |
| :--- | :--- |
| **`time()`** | Returns the current time as a scalar. |
| **Sample Value vs Scrape Time** | The timestamp we use is the **value** of the metric (e.g., 1713256800). |
| **Sawtooth Pattern** | The classic visual representation of "Time Since Last Event". |
| **Unit** | Standard Prometheus timestamps are always in **seconds**. |

---

## 5. Summary Table

| Goal | PromQL Expression |
| :--- | :--- |
| **Current Age** | `time() - metric_timestamp_seconds` |
| **Filter by Age** | `(time() - metric_timestamp_seconds) > 3600` (e.g., older than 1 hour) |
| **Machine Uptime** | `time() - node_boot_time_seconds` |
