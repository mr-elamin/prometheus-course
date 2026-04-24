# Lab 11.3: Mastering Set Operations (and, or, unless)

Set operations in PromQL allow you to correlate two vectors based on their **labels**. Unlike arithmetic operators (like `+`, `-`, `/` or `*`), set operators are about **existence**: "Does this label set exist in both lists?"

---

## 0. Theoretical Visualization (Mental Model)
Think of these as working with "ID Cards" (the Label Sets).

Assume:
*   **Vector A**: `[1, 2, 3, 4, 5, 6]`
*   **Vector B**: `[2, 5, 7]`

### `A and B` (Intersection)
*   **Logic**: "Show me what is in A **BUT ONLY IF** it also exists in B."
*   **Math**: $\{1, 2, 3, 4, 5, 6\} \cap \{2, 5, 7\}$
*   **Result**: `[2, 5]` (The values come from A).

### `A or B` (Union)
*   **Logic**: "Show me everything in A. If something is in B but NOT in A, add that too."
*   **Math**: $\{1, 2, 3, 4, 5, 6\} \cup \{2, 5, 7\}$
*   **Result**: `[1, 2, 3, 4, 5, 6, 7]` (Note: `2` and `5` are not duplicated; A takes priority(the values come from the left side in prometheus)).

### `A unless B` (Complement / Relative Difference)
*   **Logic**: "Show me everything in A **EXCEPT** those that also exist in B."
*   **Math**: $A \setminus B$ (or $A - B$)
*   **Result**: `[1, 3, 4, 6]` (Exactly as you calculated! $2$ and $5$ are removed).

---

![alt text](image.png)

Note: A unless B `( A - B )` is technically the Relative Complement (also known as the Set Difference).

---

## 1. The `and` Operator (Intersection)
**Definition**: Returns series from the **left** side that have a matching label set on the **right** side.

### Real-World Use Case: "High Traffic Errors"
Show me the error rates, but **only** for paths that have at least 10 requests per second total. (Ignore low-traffic "noise").

```promql
# Left side: The thing you want to see (Error Rate)
sum without(status) (rate(demo_api_request_duration_seconds_count{status="500"}[5m]))
and
# Right side: The filter condition (Traffic > 10)
sum without(status) (rate(demo_api_request_duration_seconds_count[5m])) > 10
```

**Exam Tip**: The result only contains the values from the **Left side**. The Right side acts purely as a filter.

---

## 2. The `or` Operator (Union)
**Definition**: Returns all series from the **left**. If a label set is **missing** on the left but exists on the **right**, it includes the one from the right.

### Real-World Use Case: "The Zero-Fill Trick"
In Prometheus, if there are 0 errors, the metric often **disappears** entirely. If you want to see a `0` on your graph instead of a gap:

```promql
# Left side: Actual errors (might be empty). (retrun all the results in this left side, if no error 500 hit the path, it would be empty, but we need 0 instead of empty)
sum by(path) (rate(demo_api_request_duration_seconds_count{status="500"}[5m]))
or
# Right side: All paths multiplied by 0 (always 0) (if the vector is missing on the left, it return the zero from the right)
sum by(path) (rate(demo_api_request_duration_seconds_count[5m])) * 0
```
**Result**: You now see every path. If it had errors, you see the error rate. If it had 0 errors, you see `0`.

---

## 3. The `unless` Operator (Complement)
**Definition**: Returns series from the **left** side **only if** they do NOT exist on the **right** side.

### Real-World Use Case: "Excluding Known Issues"
Show me all failing pods, **unless** they are in the `maintenance` namespace.

```promql
up == 0 
unless 
on(pod) kube_pod_labels{label_maintenance="true"}
```

---

## 4. Summary Table for the Exam

| Operator | Logic | Resulting Value | Resulting Labels |
| :--- | :--- | :--- | :--- |
| **`and`** | "Both exist" | From Left | From Left |
| **`or`** | "Either exists" | Left (if exists) else Right | Left (if exists) else Right |
| **`unless`** | "Exists only on Left" | From Left | From Left |

### Important Rule: 
Set operators use **Default Matching**. They look for an **exact match** of all labels. If the labels don't match exactly, you must use `on()` or `ignoring()`.

---

## 5. Lab Exercise
Find all your custom CPU metrics, **unless** they are currently `idle`:
```promql
custom_node_cpu_seconds_total 
unless 
custom_node_cpu_seconds_total{mode="idle"}
```
*(This is a great way to filter out the "noise" of idle cores when looking for CPU bottlenecks).*
