# Summaries vs. Histograms: The Complete Guide

One of the most common points of confusion in Prometheus is understanding how These two metric types work, how to name them, and which one to use.

---

## 1. Terminating the Naming Confusion

You asked: *"Why is the naming like this? Is it `seconds_count` or `count_seconds`?"*

### The "Base Metric Name" Rule
In Prometheus, the metric name describes **WHAT** you are measuring. The suffix describes **HOW** you are measuring it.

Metric Name: `http_request_duration_seconds`
- **What**: Duration of HTTP requests.
- **Unit**: Seconds.

Now, add the suffixes:
1.  `_count`: The total **number of observations** (How many requests?).
2.  `_sum`: The total **sum of the values** (What is the total time all requests took?).

### The Logic to Avoid Confusion:
Think of it as a question and answer:
- **`_count`**: "How many times did this happen?" (Result: A number of events).
- **`_sum`**: "What is the total 'weight' of all those events?" (Result: A total value in seconds, bytes, etc.).

**Example:**
- `http_request_duration_seconds_count 100` → 100 requests happened.
- `http_request_duration_seconds_sum 10.5` → Those 100 requests took a total of 10.5 seconds.
- **Average calculation**: `sum / count` (10.5 / 100 = 0.105s average).

---

## 2. Summary: Client-Side Percentiles

A **Summary** calculates percentiles **inside your application** before sending them to Prometheus.

### How it works (Example):
A **Summary** says: *"I will do the math inside my own code and tell you exactly what the 95th percentile is right now."*

*   **Example Metric:** `go_gc_duration_seconds` (A common built-in Go metric).
*   **What the Exporter sends to Prometheus:**
    ```text
    # Quantiles (The "Summary" part)
    go_gc_duration_seconds{quantile="0.5"} 0.00012
    go_gc_duration_seconds{quantile="0.9"} 0.00045
    go_gc_duration_seconds{quantile="0.99"} 0.00123
    
    # Metadata (Crucial for rates)
    go_gc_duration_seconds_sum 1.45       # Total time spent in GC
    go_gc_duration_seconds_count 1240    # Total number of GC cycles
    ```

### Output Example:
```text
# Quantiles are "ceilings" (Value OR LESS)
http_request_duration_seconds{quantile="0.5"} 0.05  # 50% of requests took 0.05s or less (Median)
http_request_duration_seconds{quantile="0.9"} 0.12  # 90% of requests took 0.12s or less
http_request_duration_seconds{quantile="0.99"} 0.50 # 99% of requests took 0.50s or less
```

### How it works (Calculation):
1.  Your app keeps a "sliding window" of data in its RAM (e.g., the last 10 minutes).
2.  Every time a request finishes, the app adds it to a list.
3.  When Prometheus asks for metrics, the app **sorts the list** and finds the value at the rank you asked for.
    -   **90th Percentile (0.9)**: The "ceiling" value where 90% of requests are faster than this. It is **NOT** an average.

**WHY IS IT MORE ACCURATE?**
Because the App has the *exact* list of every duration (e.g., 0.1152s). It can pick the exact mathematical 90th entry from its sorted list.

**CRITICAL LIMITATION:** You **cannot** aggregate summaries. (See "The Math Trap" below).

---

## 3. Histogram: Server-Side Buckets

A **Histogram** does not calculate percentiles in your app. It just counts observations in **cumulative buckets**.

### How it works (Example):
A **Histogram** says: *"I don't know the percentiles. I'll just count how many requests fell into these 'buckets' and let Prometheus figure out the math later."*

*   **Example Metric:** `http_request_duration_seconds_bucket`
*   **What the Exporter sends to Prometheus:**
    ```text
    # "le" means "Less than or equal to" (Cumulative counts)
    http_request_duration_seconds_bucket{le="0.1"} 10  # 10 requests were 0.1s or less
    http_request_duration_seconds_bucket{le="0.5"} 60  # 60 requests were 0.5s or less (includes the 10 above)
    http_request_duration_seconds_bucket{le="1.0"} 90  # 90 requests were 1.0s or less
    http_request_duration_seconds_bucket{le="+Inf"} 100 # EVERY request (Total count)
    
    # Metadata
    http_request_duration_seconds_sum 82.5
    http_request_duration_seconds_count 130
    ```

### How it works (Calculation):
1.  You define "buckets" in your code (e.g., `< 0.1s`, `< 0.5s`, `< 1s`).
2.  Buckets are **Cumulative**: if a request takes `0.05s`, it goes into the `0.1` bucket, the `0.5` bucket, and the `1.0` bucket.
3.  Prometheus (the server) estimates the percentile using **Linear Interpolation**.


**ACCURACY vs. BUCKETS:**
- **Estimation**: Prometheus doesn't know the exact values inside a bucket. It assumes they are spread out evenly.
- **Precision**: The **more buckets** you define, the more accurate the calculation becomes because the "estimation range" gets smaller.

**CRITICAL BENEFIT:** You **can** aggregate histograms. 

---

## 4. The "Math Trap": Why you can't aggregate Summaries

Imagine you have two pods: `Pod A` and `Pod B`. You want to know the **Global p90** (the latency 90% of your users see).

*   **Pod A (New, empty):**
    *   Has only **10 requests**.
    *   p90 = **10ms**.
*   **Pod B (Old, busy):**
    *   Has **10,000 requests**.
    *   p90 = **500ms**.

### What happens if you use `avg()` on a Summary?
Query: `avg(go_gc_duration_seconds{quantile="0.9"})`
1.  It takes (10ms + 500ms) = 510ms.
2.  Divided by 2 = **255ms**.

**Your Graph says: "p90 is 255ms." This is a LIE.**
Out of 10,010 total users, **10,000 of them** (over 99% of your traffic!) are actually experiencing **500ms** latency. The "Global p90" should be very close to **500ms**. 

**The Lesson:** Summaries don't know the "weight" (traffic) of other pods. Averaging percentiles is mathematically illegal.

---

## 5. Querying and Graphing

### The Sliding Window Graph
When you run a query like:
```promql
histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))
```
- The `rate(...[5m])` calculates the per-second increase over a **sliding 5-minute window**.
- In a Grafana graph, this calculation happens at every "step" (pixel). 
- The result is a smooth line showing you how the 95th percentile moved up or down over time.


| Feature | Summary | Histogram |
| :--- | :--- | :--- |
| **Where is the math?** | Inside **Your App** | Inside **Prometheus** (Query time) |
| **Aggregation** | ❌ NO (Cannot sum pods) | ✅ YES (Perfect for Kubernetes) |
| **App Performance** | Higher CPU/RAM (must sort list) | Lower (just increments counters) |
| **Metrics Overhead** | Small (just a few quantiles) | Large (one line per bucket) |
| **Accuracy** | High (calculated from exact list) | Estimated (assumes linear distribution in bucket) |
| **Sliding Window** | Usually last 5-10 mins | Any time range you query (1h, 1d, 1mo) |

---

## Summary of the Summary
- **Use Histograms** for almost everything. They give you the flexibility to query any time range and aggregate across many instances.
- **Use Summaries** only if you have a legacy application where you absolutely cannot run a complex PromQL query, or if you need 100% exact precision for a single instance that will never be part of a cluster.

### PRO TIP for PromQL:
To calculate the 95th percentile from a Histogram over the last 5 minutes:
```promql
histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))
```
Notice we `sum` the buckets **before** we calculate the quantile. This is only possible with Histograms!
