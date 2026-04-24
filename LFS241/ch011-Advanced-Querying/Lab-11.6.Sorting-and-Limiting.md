# Lab 11.6: Sorting and Limiting (Finding the "Heaviest" Users)

In the PCA exam, you'll need to know how to organize your results to find "Top Talkers" or "Outliers" in a cluster.

---

## 1. Sorting Results (`sort` and `sort_desc`)
Sorting changes the order of the series in the **Table View**.

*   **`sort(vector)`**: Sorts values from smallest to largest (Ascending).
*   **`sort_desc(vector)`**: Sorts values from largest to smallest (Descending). **Most common for finding bottlenecks.**

### Example: Find the busiest API paths
```promql
sort_desc(
  sum by (path) (rate(demo_api_request_duration_seconds_count[5m]))
)
```

**⚠️ Exam Warning:**
Sorting **only affects the Table view**. It has zero effect on graphs because graphs plot data based on time (X) and value (Y), not the order they were returned in.

---

## 2. Limiting Results (`topk` and `bottomk`)
If you have 1,000 pods but only want to see the 3 with the highest memory usage, use these **Aggregation Operators**.

### The `topk` Formula:
```promql
topk(k, vector)
```

### Example: Show top 3 CPU users
```promql
topk(3, sum by (instance) (rate(node_cpu_seconds_total[5m])))
```

---

## 3. The "Graph Confusion" (Multi-Series Trap)
One of the trickiest parts of the PCA exam is understanding why a `topk(3, ...)` graph might show **more than 3 lines**.

### Why?
1.  **Independent Evaluation**: Prometheus evaluates the query at every single point on the graph.
2.  **Changing Winners**: 
    *   At 12:00, Pod A, B, and C were the top 3.
    *   At 12:05, Pod D, E, and F became the top 3.
3.  **Result**: The graph will show **all 6 lines** over the full time range because each one was in the "Top 3" at some point.

---

## 4. Summary Table for the Exam

| Feature | `sort` / `sort_desc` | `topk` / `bottomk` |
| :--- | :--- | :--- |
| **Type** | Function | Aggregation Operator |
| **Effect** | Changes order only. | Drops all but $k$ series. |
| **Usage** | `sort_desc(rate(...))` | `topk(5, rate(...))` |
| **Best For** | Manual inspection in a table. | Dashboards and Alerting. |

### Lab Exercise: 
Sort your custom CPU metrics by value to see which core is working hardest:
```promql
sort_desc(rate(custom_node_cpu_seconds_total[1m]))
```
