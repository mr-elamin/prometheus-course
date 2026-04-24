# Lab 18.0: Recording Rules (PCA Exam Study Guide)

## 1. What are Recording Rules?
Recording rules allow you to pre-compute expensive or frequently used PromQL expressions and save the result as a **new set of time series**.

### The Three Main Reasons to Use Them (PCA Exam Core)
1.  **Efficiency / Performance**: Pre-recording expensive queries (like `rate` over 10,000 instances) makes dashboards load much faster.
2.  **Convenience**: Acts as a "shorthand" for long, complex expressions.
3.  **Federation**: Aggregates data at a "child" Prometheus server so a "parent" server only has to pull the summary, not the raw details.

---

## 2. How it works Internally
*   Prometheus evaluates the `expr` at every `evaluation_interval` (e.g., every 15s).
*   The result is saved to the database under the name defined in `record`.
*   **Important**: Recording rules **cannot** back-fill data. They only start recording from the moment they are created.

---

## 3. Best Practices: Naming Convention
Prometheus recommends a specific format: `level:metric:operation`
*   **Level**: The aggregation level (e.g., `job`, `instance`).
*   **Metric**: The original metric name.
*   **Operation**: What you did to it (e.g., `rate5m`, `sum`).

**Example**: `job:demo_api_request_duration_seconds_count:rate5m`

---

## 4. Deep Dive: The Histogram & Percentile Strategy
Calculating percentiles (e.g., p99) over long time windows (e.g., 30 days) is the most common reason to use Recording Rules.

### The Problem (Raw & Expensive)
To calculate 30-day latency targets without a rule, Prometheus has to load every single raw bucket sample for a month, calculate rates, and then run a quantile calculation:
```promql
# ❌ VERY SLOW: Reads millions of points from disk
histogram_quantile(0.99, 
  sum by (le) (rate(demo_api_request_duration_seconds_bucket[30d]))
)
```

### The Solution (Pre-Cooked & Fast)
We break the math into two steps.

**Step 1: The Building Block (Recording Rule)**
Store the "Heavy Math" (Rate + Sum) into a new metric every few seconds.
```yaml
- record: job:demo_api_request_duration_seconds_bucket:rate5m
  expr: sum by (le, job) (rate(demo_api_request_duration_seconds_bucket[5m]))
```

### The "Golden Rule": Record Building Blocks, Not Final Answers
A common mistake is trying to record the "Final Result" (like a fixed 30-day average). This is a **dead end** because you can't reuse it.

**The Strategy: Small Reusable Blocks**
By recording only the `rate5m`, you create a "Building Block" that gives you total flexibility in your dashboards.

*   **1-hour average**: `avg_over_time(job:metric:rate5m[1h])`
*   **7-day average**: `avg_over_time(job:metric:rate5m[7d])`
*   **30-day average**: `avg_over_time(job:metric:rate5m[30d])`

**Why this matters for the PCA Exam:**
If you record the 30-day average directly, you have to create a **new recording rule** for every time window you want to see. If you record the 5-minute rate, you can calculate **any** time window instantly using one single metric.

**Rule of Thumb**: Record the **Rate**, but leave the **Time Window** (`avg_over_time`) for the query.

**Step 2: The Final Query (Dashboard)**
Instead of recalculating the rate of raw data, we simple **average** our pre-calculated 5-minute rates over the 30-day window.
```promql
# ✅ INSTANT: Reads significantly fewer points
histogram_quantile(0.99, 
  sum by (le) (avg_over_time(job:demo_api_request_duration_seconds_bucket:rate5m[30d]))
)
```

### Why use `avg_over_time`?
1. **Rule of 1-to-1**: Once you record a `rate`, you can't run `rate()` on it again (you can't calculate the speed of speed).
2. **The Goal**: We want the "Average Rate" over the last 30 days. `avg_over_time` takes the history of our pre-cooked 5m rates and squashes them into a single 30-day average number that `histogram_quantile` can understand.

---

## 5. Practical Implementation

### Step 1: Create the Rules File
Create `rules/recording_rules.yml`:
```yaml
groups:
  - name: demo-service-aggregates
    interval: 5s # <--- THIS overrides the global `evaluation_interval: 15s` in the prometheus config for this group ONLY!
    rules:
      - record: job:demo_api_request_duration_seconds_count:rate5m
        expr: sum by(job) (rate(demo_api_request_duration_seconds_count[5m]))
```

### Step 2: Update `prometheus.yml`
```yaml
rule_files:
  - "/etc/prometheus/rules/*.yml" # If using wildcard, it will pick it up automatically!
```

---

## 5. Comparison: Alerting Rules vs. Recording Rules

| Feature | Recording Rules | Alerting Rules |
| :--- | :--- | :--- |
| **Output** | A new Time Series | A notification to Alertmanager |
| **Field Name** | `record:` | `alert:` |
| **Evaluation** | Constant (every interval) | Constant (every interval) |
| **Visibility** | Found in "Rules" or "Graph" | Found in "Alerts" |

---

## 6. PCA Exam: Key "Gotchas"
*   **Q: Can I use recording rules to fix slow Grafana dashboards?** 
    *   *A: Yes, this is the primary use case.*
*   **Q: Do recording rules save space?** 
    *   *A: No, they actually use a tiny bit more space because you are storing a NEW metric. However, they save CPU and Memory during queries.*
*   **Q: When is a query "expensive"?** 
    *   *A: When it involves many series (high cardinality) or long time ranges (e.g., `[30d]`).*
