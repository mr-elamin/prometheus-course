# Prometheus Aggregation Operators: Grouping and Summarizing Data

In Prometheus, an expression often returns many time series (e.g., one for every node, container, or disk). **Aggregation Operators** allow you to combine these multiple series into a smaller number of series, or even a single value.

---

## 1. The Modifiers: `by()` vs `without()`

Before looking at the operators, you must understand how to group the data.

*   **`by (label1, label2, ...)`**: Only keep the specified labels. All other labels are discarded.
*   **`without (label1, label2, ...)`**: Remove only the specified labels. All other labels are kept.

> **Analogy:** If you have a bag of colored shapes, `by(color)` groups them into piles of "Red", "Blue", etc. `without(shape)` does the same thing if color and shape were the only labels.

---

## 2. Basic Aggregators

These are the most common operators used for general reporting.

### `sum()` — The Totalizer
Calculates the total sum of all values in the group.
*   **Query:** `sum(node_memory_MemFree_bytes) by (job)`
*   **Example:** If you have 3 nodes with 1GB, 2GB, and 3GB free, this returns **6GB**.

### `avg()` — The Average
Calculates the mathematical mean of all values.
*   **Query:** `avg(node_cpu_seconds_total) by (instance)`
*   **Example:** Useful for finding the "average CPU usage" across a cluster.

### `min()` and `max()` — The Extremes
Find the smallest or largest value in the group.
*   **Query:** `max(node_load1) by (instance)`
*   **Example:** "Which node has the highest load right now?"

### `count()` — The Quantity
Counts the **number of series** in the group, not their values.
*   **Query:** `count(up{job="kubernetes-nodes"})`
*   **Example:** If 50 nodes are up, this returns the number **50**.

---

## 3. Statistical Aggregators

Used for deeper analysis of distribution and performance variance.

### `stddev()` — Standard Deviation
Calculates how spread out the numbers are from the average.
*   **Query:** `stddev(http_request_duration_seconds) by (path)`
*   **Interpretation:** A high `stddev` means response times are "jittery" (some fast, some very slow). A low `stddev` means performance is consistent.

### `stdvar()` — Standard Variance
The square of the standard deviation.
*   **Query:** `stdvar(process_resident_memory_bytes)`
*   **Use Case:** Primarily used in academic or highly specific statistical analysis.

---

## 4. Parameterized Aggregators

These operators require an extra argument (like a number $k$ or a percentage $\phi$).

### `topk(k, ...)` and `bottomk(k, ...)`
Selects the top $k$ or bottom $k$ series by value.
*   **Query:** `topk(5, engine_daemon_container_states_containers{state="running"})`
*   **Example:** Show ONLY the 5 nodes with the most running containers.

### `quantile(φ, ...)`
Calculates the $\phi$-quantile (0 to 1).
*   **Query:** `quantile(0.9, http_request_duration_seconds)`
*   **Interpretation:** Returns the value below which 90% of the data falls (the 90th percentile). Highly useful for measuring **Latency SLOs**.

### `count_values("label_name", ...)`
Counts the number of series that have the **exact same value**. It creates a new label to store that value.
*   **Query:** `count_values("version", software_version_info)`
*   **Example Output:**
    *   `{version="1.2.0"} 15` (15 instances are running version 1.2.0)
    *   `{version="1.1.9"} 2` (2 instances are still on the old version)

---

## 5. Summary Reference Table

| Operator | Action | Takes Argument? | Best For... |
| :--- | :--- | :---: | :--- |
| **`sum()`** | Add values | No | Totals (Requests, Bytes) |
| **`avg()`** | Mean value | No | General health metrics |
| **`min()` / `max()`** | Smallest/Largest | No | Identifying outliers |
| **`count()`** | Number of series | No | Inventory (How many pods?) |
| **`quantile()`** | Percentiles | **Yes $(\phi)$** | Latency / User Experience |
| **`topk()`** | Top $N$ results | **Yes $(k)$** | Heavy-hitter lists |
| **`count_values()`** | Frequency count | **Yes (label)** | Version tracking / Status counts |

---

## 6. Real-World Example: Combining Aggregation with Functions

You can nest functions inside aggregation operators to get sophisticated insights:

**"Find the average rate of change for disk growth across all nodes in the 'prod' environment:"**

```promql
avg(
  deriv(node_filesystem_free_bytes{env="prod"}[15m])
) without (instance, device, mountpoint)
```

1.  **`deriv(...[15m])`**: Calculates the speed of disk filling for every single disk on every node.
2.  **`avg(...)`**: Takes all those speeds and averages them.
3.  **`without(...)`**: Strips the specific disk/node info to give you a single "Global Average Speed" for your fleet.
