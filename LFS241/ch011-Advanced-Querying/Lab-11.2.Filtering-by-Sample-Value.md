# Lab 11.2: Filtering by Sample Value & Binary Comparisons

In PromQL, selecting series by labels is only half the battle. For the PCA exam, you must master filtering series based on their **actual values** (e.g., "Show me values > 100").

---

## 1. Basic Threshold Filtering
You can filter any instant vector by adding a comparison operator (`>`, `<`, `>=`, `<=`, `==`, `!=`) and a scalar number.

### Simple Example:
Select only request rates for `500` errors that are higher than `0.2` per second:
```promql
rate(demo_api_request_duration_seconds_count{status="500"}[5m]) > 0.2
```

**Exam Tip:**
*   If a series value is `0.1`, it is **dropped** from the result entirely.
*   This is the fundamental building block for **Alerting Rules**.

---

## 2. Dynamic Comparisons (Vector vs. Vector)
You can compare two different sets of time series. This is common when you want to find "Outliers" or "Relative Errors".

### The "50x Error" Pattern:
Find paths where the `500` error rate is at least **50 times higher** than the total traffic for that specific path/method.

```promql
rate(demo_api_request_duration_seconds_count{status="500"}[5m]) * 50 
> ignoring(status) 
sum without(status)(rate(demo_api_request_duration_seconds_count[5m]))
```

### Key Logic Breakdown:
1.  **Left Side**: Error rate multiplied by 50.
2.  **`ignoring(status)`**: Allows the comparison to happen even though the Left side has `status="500"` and the Right side (the sum) has no status label.
3.  **Condition**: Only return series where the error spike is significantly higher than the baseline.

---

## 3. The `bool` Modifier
Normally, a comparison acts as a **filter** (it removes data). If you want to keep the data but just see a `0` or `1`, use the `bool` modifier.

| Query | Result |
| :--- | :--- |
| `http_requests > 10` | Returns only values above 10. |
| `http_requests > bool 10` | Returns **1** if > 10, and **0** if <= 10. |

**Why use `bool`?**
It is perfect for creating dashboards where you want a green/red "status" light regardless of the actual number.

---

## 4. Summary Table for Comparison Operators

| Operator | Usage | Purpose |
| :--- | :--- | :--- |
| `>` / `<` | `val > 100` | Filter out small/large values. |
| `==` / `!=` | `status == 1` | Check for exact states (e.g. up/down). |
| `bool` | `val > bool 5` | Convert value to 0 or 1 (Status logic). |
| `ignoring` | `v1 > ignoring(l) v2` | Match series that have different labels. |

---

## 5. Lab Exercise
Try to find any instance where the CPU system usage is higher than the user usage:
```promql
custom_node_cpu_seconds_total{mode="system"} > custom_node_cpu_seconds_total{mode="user"}
```
*(Note: This might return nothing if your system is healthy!)*
