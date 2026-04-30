# Prometheus Counter Metrics: Analyzing Throughput and Totals

Unlike **Gauges**, which can go up and down, **Counters** are designed to only ever increase (or reset to zero if the process restarts). They represent a cumulative total, like "Total Requests Handled" or "Total Bytes Sent."

To make sense of a counter, we don't look at the raw value (which grows forever); we look at the **rate of change**. For this, we use `rate()`, `irate()`, and `increase()`.

---

## 1. `rate()` — The Steady Average

`rate()` calculates the average per-second increase of a counter over a specific time window. It considers **every data point** in that window to provide a smooth, averaged result.

*   **Query:** `rate(http_requests_total[5m])`
*   **Result:** The average number of requests per second over the last 5 minutes.
*   **Analogy:** "What was my average driving speed over the last 5 kilometers?"

### How `rate()` is Calculated (Step-by-Step):
Imagine 4 points collected every 15s in a `[1m]` window:
1.  **Collect points:** `[100, 115, 130, 160]`
2.  **Calculate total increase:** $160 - 100 = 60$.
3.  **Divide by time:** $60 \text{ units} / 60 \text{ seconds} = 1.0 \text{ per second}$.
4.  **Plotting:** Prometheus draws a dot at **1.0**.

**Why use `rate()`?**
It is the gold standard for **Alerting** and **Long-term Trending**. Because it averages over many points, it filters out tiny "jitter" spikes and gives you a reliable view of system load.

---

## 2. `irate()` — The "Instant" Rate (The Zoom Lens)

`irate()` (Instant Rate) only looks at the **last two data points** in the window and ignores everything else. It calculates how fast the counter was moving at the very end of the window.

*   **Query:** `irate(http_requests_total[5m])`
*   **Result:** The "speedometer" reading right now.
*   **Analogy:** "What is my car's speedometer showing at this exact second?"

### How `irate()` is Calculated (Step-by-Step):
Imagine the same points: `[100, 115, 130, 160]`
1.  **Identify last two points:** `130` and `160`.
2.  **Calculate delta:** $160 - 130 = 30$.
3.  **Calculate time between them:** 15 seconds.
4.  **Calculate rate:** $30 \text{ units} / 15 \text{ seconds} = 2.0 \text{ per second}$.
5.  **Plotting:** Prometheus draws a dot at **2.0**.

**Why use `irate()`?**
It is best for **Dashboards** and **High-resolution troubleshooting**. If your server has a sudden "burst" of traffic for 2 seconds, `rate()` will smooth it out (hide it), but `irate()` will show a sharp peak.

---

## 3. `increase()` — The Totalizer

`increase()` calculates the **total amount** the counter added up over the window. Ironically, it is actually just `rate()` multiplied by the number of seconds in your window.

*   **Query:** `increase(http_requests_total[1h])`
*   **Result:** "How many total requests did we get in the last hour?"
*   **Analogy:** "How many steps did I walk today?"

### How `increase()` is Calculated:
1.  Prometheus calculates the `rate()` per second.
2.  It multiplies that rate by the window size.
    *   $\text{total} = \text{rate} \times 3600 \text{ (for 1h)}$.

**Note on "Extrapolation":** Because Prometheus might not have a data point exactly at the start and end of your window, it "guesses" (extrapolates) slightly. This is why `increase()` sometimes returns a decimal (like `105.2` requests), which looks weird but is mathematically more accurate for a rate-based calculation.

---

## 4. The Magic of Counter Resets

One of the most powerful features of these three functions is **Reset Handling**.

If your service restarts, the counter goes from `1,000,000` back to `0`. If you did a simple subtraction, you would get a massive negative number ($-1,000,000$).

**How Prometheus handles it:**
When `rate()`, `irate()`, or `increase()` see a value that is smaller than the previous value, they assume a **reset** occurred. They effectively treat the drop as:
1.  The counter went from `old_value` to `... some high value`.
2.  It restarted at `0` and reached `new_value`.
3.  They "stitch" the two parts together so your graph shows a continuous positive growth instead of a giant dip.

---

## 5. Comparison: `rate` vs `irate` vs `increase`

| Feature | `rate()` | `irate()` | `increase()` |
| :--- | :--- | :--- | :--- |
| **Data Used** | All points in window | Last 2 points only | All points in window |
| **Output Unit** | Per-second average | Per-second (instant) | Total units |
| **Graph Look** | Smooth, stable | Spiky, high-detail | Smooth, follows `rate` |
| **Best For** | Alerts, SLOs, Trends | Dashboards, Debugging | Business Reports (e.g., Daily Totals) |

### The "Zoom Rule":
- If the graph looks like a flat line and you want to see if there are tiny "bursts," switch to **`irate`**.
- If the graph is too spiky and messy to understand the trend, switch to **`rate`**.

---

## 6. Numerical Example: A Step-by-Step Walkthrough

Suppose we have a counter `api_calls_total` scraped every 10 seconds.
Window: `[30s]`.

| Time | Value | $\Delta$ from last |
| :--- | :---: | :--- |
| 10:00:00 | 100 | - |
| 10:00:10 | 120 | +20 |
| 10:00:20 | 130 | +10 |
| 10:00:30 | 170 | +40 |

#### 1. Calculating `sum(increase(...[30s]))`:
- Total change in window: $170 - 100 = 70$.
- **Result:** **70**.

#### 2. Calculating `sum(rate(...[30s]))`:
- Total change: $70$.
- Seconds in window: $30$.
- Math: $70 / 30 = 2.33$.
- **Result:** **2.33 calls/sec**.

#### 3. Calculating `sum(irate(...[30s]))`:
- Last two points: `130` and `170`.
- Last change: $170 - 130 = 40$.
- Seconds between them: $10$.
- Math: $40 / 10 = 4.0$.
- **Result:** **4.0 calls/sec**.

**The difference:** `rate` says we are averaging ~2 calls/sec, but `irate` reveals that *at the very last second*, the speed actually jumped to 4 calls/sec!
