# Prometheus Functions & Aggregations Cheat Sheet

This guide covers the essential functions and aggregators required for the Linux Foundation Prometheus Certified Associate (PCA) exam.

---

## 1. Metric Type vs. Function Compatibility

| Function | Compatible Metric Type | Input Type | Output Type | Business Use Case |
| :--- | :--- | :--- | :--- | :--- |
| **rate()** | Counter | Range Vector | **Instant Vector** | Avg. requests per second over 5m. |
| **irate()** | Counter | Range Vector | **Instant Vector** | Fast-moving spikes (uses last 2 points). |
| **increase()** | Counter | Range Vector | **Instant Vector** | Total requests added in the last 1 hour. |
| **delta()** | Gauge | Range Vector | **Instant Vector** | Temp change in the last 15 minutes. |
| **idelta()** | Gauge | Range Vector | **Instant Vector** | Difference between the last 2 gauge points. |
| **deriv()** | Gauge | Range Vector | **Instant Vector** | How fast a disk is filling up (slope). |
| **predict_linear()** | Gauge | Range Vector | **Instant Vector** | Predict when disk will hit 0 in X seconds. |
| **histogram_quantile()**| Histogram| Instant Vector | **Instant Vector** | Calculate P99 latency (uses buckets). |
| **absent()** | Any | Instant Vector | **Instant Vector** | Alerting: Check if a metric is missing. |

---

## 2. Instant Vector Aggregators (`sum`, `avg`, etc.)
These take a group of series (Instant Vector) and merge them into a smaller group or a single number.

| Aggregator | Description |
| :--- | :--- |
| **sum()** | Adds all values together. |
| **avg()** | Calculates the arithmetic mean. |
| **min() / max()** | Returns the smallest or largest value in the group. |
| **count()** | Counts the number of series in the vector. |
| **stddev() / stdvar()** | Standard deviation and variance. |
| **topk(k, ...)** | Returns the top `k` highest values. |
| **bottomk(k, ...)** | Returns the bottom `k` lowest values. |
| **quantile(φ, ...)** | Calculates the φ-quantile (0 to 1). |

### Aggregation Modifiers: `by()` vs. `without()`
When you aggregate, you lose all labels by default (returning a single number). Modifiers allow you to keep or drop specific labels.

- **`by (labels...)`**: Keep **only** the labels listed. Drop everything else.
    - *Example:* `sum by (instance) (metric)` → Result has ONLY `instance` label.
- **`without (labels...)`**: Drop the labels listed. Keep **everything else**.
    - *Example:* `sum without (cpu) (metric)` → Result has all labels EXCEPT `cpu`.

**Exam Tip:** Use `by` when you know exactly what you want (e.g., "per-instance"). Use `without` when you want to remove a high-cardinality "noise" label but keep things like `job`, `service`, etc.

---

## 3. Over-Time Aggregators (`_over_time`)
These look at the **history** of a single series over a range of time and turn that history into a single number.

| Function | Input | Output | What it does |
| :--- | :--- | :--- | :--- |
| **sum_over_time()** | Range Vector | Instant Vector | Sum of all points in the range. |
| **avg_over_time()** | Range Vector | Instant Vector | Average value of the gauge over time. |
| **max_over_time()** | Range Vector | Instant Vector | The peak value reached during the range. |
| **min_over_time()** | Range Vector | Instant Vector | The lowest value reached during the range. |
| **count_over_time()**| Range Vector | Instant Vector | Count of samples in the range. |

---

## 4. Key Differences for the Exam

### Rate vs. Irate
- **`rate()`**: Calculates the per-second average over the **entire range**. Use this for alerting and dashboards. It is "smooth."
- **`irate()`**: Calculates the per-second average based on the **last two data points** in the range. Use this for high-resolution, "zoomed-in" views. It shows spikes better.

### Increase vs. Delta
- **`increase()`**: Only for **Counters**. It handles "counter resets" (when a process restarts and the number goes back to 0).
- **`delta()`**: Only for **Gauges**. It does NOT handle resets. It just does `Value_at_end - Value_at_start`.

### Absent
- **`absent(metric{label="value"})`**: Returns a vector with value `1` if the metric is **NOT** found.
- If the metric exists, it returns **nothing** (empty). This is essential for "Service Down" alerts.

---

## 5. Logical & Comparison Operators

| Operator | Type | Behavior |
| :--- | :--- | :--- |
| `==`, `!=` | Comparison | Filter: only returns series that match the condition. |
| `>`, `<` | Comparison | Filter: e.g., `node_load1 > 5`. |
| `and` | Logical | Intersection: returns LHS if labels match RHS. |
| `or` | Logical | Union: returns everything from LHS, plus RHS if not in LHS. |
| `unless` | Logical | Exclusion: returns LHS only if labels do NOT match RHS. |

---

## 6. Histogram-Specific Logic (Critical for Exam)

Histograms are unique because they export three types of series: `_bucket`, `_sum`, and `_count`.

| Key Concept | Typical Query Pattern |
| :--- | :--- |
| **Quantile (P95/P99)** | `histogram_quantile(0.99, sum by (le) (rate(metric_bucket[5m])))` |
| **Avg. Request Latency** | `rate(metric_sum[5m]) / rate(metric_count[5m])` |
| **Total Request Rate** | `rate(metric_count[5m])` |

### Why `sum by (le)`?
You **MUST** use `sum by (le)` (or `without`) inside `histogram_quantile`. If you don't, the quantile function will mistake buckets from different servers as a single bucket, leading to a "phantom" result that is mathematically impossible.

---

## 7. Common Syntax Pitfalls

1.  **Level 1: Basic Function**
    *   `rate(http_requests_total[5m])` ✅
2.  **Level 2: Aggregating a Function**
    *   `sum(rate(http_requests_total[5m]))` ✅
3.  **Level 3: Modifier `by()` location**
    *   `sum by(job) (rate(http_requests_total[5m]))` ✅
    *   `sum_over_time(metric[5m]) by (job)` ❌ (**Error**: Over-time functions don't take `by`)
    *   `sum by (job) (sum_over_time(metric[5m]))` ✅

---

## 8. Useful Query Patterns (Exam Tips)

### Staleness / Batch Job Failure
**Pattern:** `time() - last_success_timestamp > 300` it return the value of `time() - last_success_timestamp` if the condition is true
- **Use Case:** Detect if a backup or batch job stopped running.
- **Why:** `time()` is dynamic. If the `last_success` doesn't update, the result keeps growing.

### Per-Percentage Calculation
**Pattern:** `sum(rate(errors[5m])) / sum(rate(requests[5m])) * 100`
- **Use Case:** Calculate error rates as a percentage.
- **Rule:** Always aggregate both top and bottom *separately* before dividing.

