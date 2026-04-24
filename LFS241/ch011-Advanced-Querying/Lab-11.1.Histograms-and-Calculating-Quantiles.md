# Lab 11.1: Master Class on Histograms & Quantiles

Histograms are the "Gold Standard" for measuring latency in distributed systems (like Kubernetes). This guide breaks down the complex theory into simple, actionable concepts for your exam.

---

## 1. The Anatomy of a Histogram
When an application exposes a Histogram (e.g., `http_request_duration_seconds`), it actually sends **multiple time series** for every single label combination.

### The "Three Parts" of a Histogram:
1.  **Buckets (`_bucket`)**: Counts how many events were $\le$ a certain value (the `le` label).
2.  **The Sum (`_sum`)**: Total value of all events (e.g., total 500 seconds spent).
3.  **The Count (`_count`)**: Total number of events (e.g., 1000 requests handled).

### Understanding the `le` Label ("Less than or Equal")
Prometheus buckets are **cumulative**. This means the bucket `le="1.0"` includes everything in `le="0.5"` and `le="0.1"`.

**Example Scan at one point in time:**
*   `duration_bucket{le="0.1"} 10`  (10 fast requests)
*   `duration_bucket{le="0.5"} 45`  (Includes the 10 from above + 35 new ones)
*   `duration_bucket{le="1.0"} 120` (Includes all 45 from above + 75 new ones)
*   `duration_bucket{le="+Inf"} 130` (Every single request. **Matches the `_count` metric**)

---

## 2. The Golden Rule: Rate then Quantile
The most important rule for the PCA Exam: **Always wrap your Histogram buckets in a `rate()` before running `histogram_quantile()`.**

### Why?
*   If you don't use `rate()`, you are calculating the percentile of **every request since the app started** (years of data).
*   If you use `rate(...[5m])`, you are calculating the percentile of **current traffic** (the last 5 minutes).

### The "Magic" Formula:
```promql
histogram_quantile(
  0.95, 
  sum by (le) (rate(http_request_duration_seconds_bucket[5m]))
)
```

---

## 3. How Aggregation Works (The "Bucket Sum")
One of the best features of Histograms is that you can **merge** multiple pods into one global view.

### The Logic:
1.  **Pod A** has 10 requests in the `<0.1s` bucket.
2.  **Pod B** has 50 requests in the `<0.1s` bucket.
3.  **Summing** them together gives us a "Global Bucket" of 60 requests `<0.1s`.

### The Query Pattern:
When you want to remove labels (like `instance` or `pod`), use `sum by (le, ...labels you want to KEEP...)`.
*   **NEVER** aggregate away the `le` label. If you lose `le`, `histogram_quantile` won't know how to do the math.

**Example: Global p99 across all instances:**
```promql
histogram_quantile(0.99, sum(rate(metric_bucket[5m])) by (le))
```

---

## 4. Why is it an "Estimation"? (Linear Interpolation)
Prometheus doesn't store the exact time of every request. Instead, it uses **Linear Interpolation** to "fill in the gaps" between buckets.

### Linear Regression vs. Linear Interpolation

| Feature | Linear Regression | Linear Interpolation |
| :--- | :--- | :--- |
| **Goal** | Find a **trend** (Best Fit line) through noisy data. | Find a **missing value** between two known points. |
| **Logic** | "Based on the past, what will happen next month?" | "I know the value at 1.0s and 2.0s. What was it at 1.75s?" |
| **Usage** | Capacity planning (predicting disk full). | Calculating Percentiles (quantiles) from buckets. |

### Visual Math Example: Calculating the p90
Imagine you had **10 visitors** in the last minute. You want the **p90** (the latency for the 9th person).

**Prometheus Scrape Results:**
*   `le="1s"`: **6 requests**
*   `le="2s"`: **10 requests** (Total requests is 10)

**The Interpolation Logic:**
1.  **Find the Target Rank**: $10 \times 0.9 = \mathbf{9\text{th request}}$.
2.  **Find the "Bracket"**: The 6th request finished at **1.0s**. The 10th request finished at **2.0s**. The 9th request is somewhere in between.
3.  **The Fraction**: There are 4 requests in this bucket ($10 - 6$). Our target (9th) is the 3rd request inside that bucket ($9 - 6$). We are **75%** of the way through ($3 \div 4$).
4.  **The Result**: Start at **1.0s** + (75% of the 1.0s bucket width) = **1.75s**.

**Prometheus Result: p90 is 1.75s.**

---

## 5. Potential Errors
Because Prometheus assumes users are spread out in a "perfectly straight line" between buckets, it can be wrong if your real data is "clumped":
*   If the 7th, 8th, and 9th requests all took exactly **1.1s**, Prometheus will still guess **1.75s**.
*   **Solution**: To minimize error (Estimation Error), always define bucket boundaries close to your SLO targets.

---

## 6. Defining Buckets (Manual vs. Automatic)

### Manual (Classic Histograms)
In most Prometheus libraries (Go, Python, Java), you define buckets manually when you initialize the metric.
*   **Linear Buckets**: `(start, width, count)` -> `(10, 5, 3)` creates `10, 15, 20`.
*   **Exponential/Geometric Buckets**: `(start, factor, count)` -> `(1, 2, 4)` creates `1, 2, 4, 8`.

### The Problem with Manual Buckets
If your data falls **outside** your range (e.g., a request takes 5 minutes but your max bucket is 30s), it all goes into `+Inf`. You lose visibility.

### Automatic (Native Histograms)
Newer versions of Prometheus support **Native Histograms**. 
1.  **No Manual Buckets**: You don't define `le` labels.
2.  **Dynamic Scaling**: The library automatically creates buckets as needed.
3.  **Better Math**: Because buckets are much smaller, the "Estimation Error" from linear interpolation is almost zero.

---

## 7. Summary Table

| Feature | Classic Histogram | Native Histogram |
| :--- | :--- | :--- |
| **Labels** | Always has the `le` label. | No `le` label (stored as a complex object). |
| **Logic** | Cumulative (Bucket 1.0 contains Bucket 0.5). | Discrete buckets. |
| **Function** | `histogram_quantile(φ, series)` | `histogram_quantile(φ, series)` (Same function!) |
| **Aggregation** | Fully aggregatable using `sum`. | Fully aggregatable. |
| **Definition** | **Manual** (Must know your data range). | **Automatic** (Grows with your data). |
| **Math Tip** | Must use `rate()` or `increase()` inside. | Uses `rate()` automatically internally. |
