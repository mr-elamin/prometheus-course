# Prometheus Metric Types: Counter, Gauge, Histogram, and Summary

In Prometheus, every metric belongs to one of four core types. While **Counters** and **Gauges** track single values, **Histograms** and **Summaries** track the "distribution" of values.

---

## 1. Counter (The Odometer)
A single value that only ever **increases**.
*   **Analogy:** A car's odometer or a turnstile counter.
*   **Purpose:** Tracking total events over time.
*   **Rule:** Always use `rate()` or `increase()` on them.
*   **Example:** `http_requests_total`

## 2. Gauge (The Thermometer)
A single value that can go **up and down**.
*   **Analogy:** Temperature, Memory usage, or Bank balance.
*   **Purpose:** Tracking current state.
*   **Rule:** Do NOT use `rate()`. Use `delta()` or `deriv()`.
*   **Example:** `node_memory_usage_bytes`

---

## 3. Histogram (The Buckets)
A Histogram samples observations (like request durations) and counts them in **configurable buckets**.

### How it works:
Instead of just sending one average, a Histogram sends multiple series:
1.  **`_bucket{le="0.1"}`**: Count of requests that took $\le 0.1s$.
2.  **`_bucket{le="0.5"}`**: Count of requests that took $\le 0.5s$.
3.  **`_sum`**: Total time of all requests.
4.  **`_count`**: Total number of requests.

*   **Pros:** You can calculate **Percentiles (P99, P95)** across many servers using `histogram_quantile()`.
*   **Analogy:** Sorting mail into bins (0-10 miles away, 10-50 miles away, etc.).

---

## 4. Summary (The Client-Side Reporter)
A Summary is similar to a Histogram, but it calculates the percentiles **inside your application** before sending them to Prometheus.

### How it works:
It exports:
1.  **`{quantile="0.9"}`**: The value representing the 90th percentile.
2.  **`_sum`**: Total value.
3.  **`_count`**: Total count.

*   **Pros:** Very accurate for a single instance.
*   **Cons:** You **cannot** aggregate Summaries. You cannot calculate the "Average P99 for the whole cluster" with a Summary.
*   **Analogy:** A student who calculates their own average grade and only tells the teacher the final result.

---

## 5. Comparison: Which one to use?

| Feature | Counter | Gauge | Histogram | Summary |
| :--- | :---: | :---: | :---: | :---: |
| **Changes** | Only Up | Up & Down | Only Up (Buckets) | Varies |
| **Aggregatable?** | Yes | Yes | **Yes** | **No** |
| **Client Overhead** | Very Low | Very Low | Low | High |
| **Best For...** | Totals | Stats | Latency (Cluster) | Latency (Single App) |

---

## 7. The Histogram Mystery: Why do they look like Counters?

You’ve noticed that in the Prometheus UI, `_sum` and `_count` are labeled as **Counters**. This is not a bug!

### The Relationship: Histograms are "Compound" Types
A Histogram is not a single piece of data. It is a **logical container** that holds multiple **Counter** series.

| Name | Real Under-the-hood Type |
| :--- | :--- |
| `metric_count` | **Counter** |
| `metric_sum` | **Counter** |
| `metric_bucket` | **Counter** |

**Analogy: A Family**
- The **Histogram** is the "Family Name."
- The **`_sum`**, **`_count`**, and **`_bucket`** are the "Family Members."

Each family member is an individual **Counter**, but when they work together, they form a **Histogram**.

### Why don't you see a "Histogram" type in the query dropdown?
1.  **Prometheus UI labels individual series:** When you type `demo_api..._count`, Prometheus looks at that specific series. Since that specific series only goes up, it identifies it as a **Counter**.
2.  **The "Histogram" only exists in your mind (and math):** Prometheus doesn't have a special "Histogram series." It just has a collection of counters that it knows you will use with the `histogram_quantile()` function later.

**Summary:** 
If you see `_sum` or `_count`, you are looking at one **part** of a Histogram. The part itself is a counter, but its purpose is to be part of a histogram.
