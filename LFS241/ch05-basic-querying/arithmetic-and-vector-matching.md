# Prometheus Arithmetic & Vector Matching: The Logic of Math in PromQL

Prometheus isn't just for looking at numbers; it's a powerful calculation engine. You can do math with single numbers (Scalars) or entire groups of data (Vectors).

The hardest part of PromQL math isn't the arithmetic ($+$, $-$, $*$, $/$); it's **Vector Matching**—how Prometheus decides which numbers on the left side belong with which numbers on the right side.

---

## 1. Simple Scalar Arithmetic (The Calculator)

You can use the Prometheus query bar as a basic calculator.
*   **Query:** `(2 + 3 / 6) * 2^2`
*   **Result:** `10`
*   **Logical Order:** It follows standard math rules (Division/Multiplication first, then Addition/Subtraction).

---

## 2. Scalar-to-Vector Math (The "Apply to All")

When you do math between a **List of Series** (a Vector) and a **Single Number** (a Scalar), Prometheus applies that number to every single line in the list.

**Example: Converting Bytes to GiB**
Raw metrics are usually in bytes. To see them in GiB:
*   **Query:** `node_filesystem_size_bytes / (1024^3)`
*   **What happens:** Every single disk's size is divided by 1,073,741,824. The labels (node, disk name) remain exactly the same.

---

## 3. Vector-to-Vector Math (The "Pairing" Game)

This is where it gets interesting. When you divide one vector by another, Prometheus looks for **perfect matches**.

### The Rule of Perfect Matching:
For a calculation to work, the labels on the **Left-Hand Side (LHS)** must be **exactly identical** to the labels on the **Right-Hand Side (RHS)**.

**Example: Average Request Latency**
We have two metrics:
1.  `http_duration_sum`: Total time spent (e.g., 100 seconds).
2.  `http_duration_count`: Total number of requests (e.g., 50 requests).

*   **Query:** `rate(http_duration_sum[5m]) / rate(http_duration_count[5m])`
*   **Result:** Average latency (2 seconds per request).
*   **Why it works:** Both metrics have the same labels: `{method="GET", path="/api"}`. Prometheus pairs them up, does the division, and gives you the result with those same labels.

---

## 4. When Labels Don't Match: `on()` and `ignoring()`

If one side has labels the other side doesn't, Prometheus will return **nothing** (no match found).

**The Problem:**
You want to calculate the error ratio for `status="500"` vs all requests.
*   **LHS:** `rate(requests{status="500"}[5m])`
*   **RHS:** `rate(requests[5m])` — *Wait! This has status="200", status="404", etc.*

Prometheus tries to match `{status="500"}` with `{status="200"}` and fails.

### Solution A: `ignoring(label)`
Tell Prometheus: "Ignore these specific labels when trying to find a match."
*   **Query:**
    ```promql
    rate(requests{status="500"}[5m]) / ignoring(status) rate(requests[5m])
    ```

### Solution B: `on(label)`
Tell Prometheus: "ONLY use these specific labels to find a match."
*   **Query:**
    ```promql
    rate(requests{status="500"}[5m]) / on(instance, job) rate(requests[5m])
    ```

---

## 5. One-to-Many Matching: `group_left` and `group_right`

By default, Prometheus does **One-to-One (1:1)** matching. This means it expects one unique series on the left to match exactly one unique series on the right.

If one side has **more series** than the other for the same labels, you have a **Many-to-One (m:1)** relationship.

### The Question: Why does it work without `group_left` sometimes?

Consider your query:
`sum by (instance) (rate(...)) / on(instance) demo_num_cpus`

1.  **LHS:** After `sum by (instance)`, you have only **one value per instance**.
2.  **RHS:** `demo_num_cpus` also has only **one value per instance**.
3.  **Result:** This is a **1:1 match**. Prometheus doesn't need a "Many-to-One" modifier like `group_left`.

### The Problem: When do you NEED it?

If you **remove the sum** and want to see the rate for *every mode* (system, user, etc.) divided by the CPU count:
`rate(demo_cpu_usage_seconds_total[5m]) / on(instance) demo_num_cpus` ❌ **FAILS**

*   **LHS:** Has multiple entries per instance (mode="user", mode="system").
*   **RHS:** Has only one entry per instance.
*   **Prometheus Error:** "Multiple matches for labels: many-to-one matching must be explicit."

### The Solution: `group_left`
`group_left` says: "The side on the **Left** has many entries. Take the single value from the Right and apply it to **every** matching entry on the Left."

*   **Query:**
    ```promql
    rate(node_cpu_seconds_total[5m]) 
    / on(instance) group_left 
    node_num_cpus
    ```

**Summary of "Group" modifiers:**
- **No modifier**: Used for **1:1** matching (One series per side).
- **`group_left`**: Used for **Many-to-One** (Many series on the Left).
- **`group_right`**: Used for **One-to-Many** (Many series on the Right).

---

## 6. Summary Reference Table

| Connector | Type of Matching | When to use? |
| :--- | :--- | :--- |
| **None** | **1 : 1** | When both sides have exactly one unique result for your labels. |
| **`group_left`** | **Many : 1** | When the **Left** side has more dimensions (e.g., per-CPU, per-Method). |
| **`group_right`** | **1 : Many** | Same as above, but the "Many" side is on the **Right**. |
| **`on()`** | Filter | To specify which labels to match when they aren't identical. |
| **`ignoring()`** | Filter | To hide "temporary" labels (like `status`) that prevent a match. |

### The Golden Rule:
If your query returns **"No data"** $\rightarrow$ Check your labels with `on()`.
If your query returns **"Multiple matches"** $\rightarrow$ Use `group_left` or `group_right`.

| Modifier | What it does | When to use it |
| :--- | :--- | :--- |
d| **`on(labels)`** | Only match using these labels. | When the RHS has fewer labels than the LHS but they share a common key. |
| **`ignoring(labels)`** | Drop these labels for matching. | When you want to exclude "noise" labels like `status` or `version`. |
| **`group_left`** | Many-to-one matching. | When the Left side has more specific dimensions (e.g., per-CPU, per-Method). |
| **`group_right`** | One-to-many matching. | Same as above, but the "Many" side is on the Right. |

### The Golden Checklist for Math:
1.  **Do my labels match?** If no, use `on()` or `ignoring()`.
2.  **Is one side "bigger" (more series) than the other?** If yes, use `group_left` or `group_right`.
3.  **Are the metric names the same?** Doesn't matter! Prometheus only looks at labels for math.


### Summary: Vector Matching Rules

| Match Type | Operator/Modifier | Key Requirement | Resulting Labels |
| :--- | :--- | :--- | :--- |
| **1 : 1** (Identical) | `LHS / RHS` | Labels MUST match exactly on both sides. | Merged labels from both sides. |
| **1 : 1** (Partial) | `LHS / on(L) RHS` | Match ONLY on the specific labels in `on()`. | **ONLY** the labels listed in `on()`. |
| **Many : 1** | `LHS / on(L) group_left RHS` | Match via `on`, but allows multiple rows on the **Left**. | Keeps all labels from the **Left** side. |
| **1 : Many** | `LHS / on(L) group_right RHS` | Match via `on`, but allows multiple rows on the **Right**. | Keeps all labels from the **Right** side. |

---

### Adil's Rule of Thumb:
1.  **Strict Identical**: No `on()`, `ignoring()`, or `group_` needed if every label set matches 1-to-1.
2.  **Label Mismatch (1:1)**: Use `on()` or `ignoring()` to bridge the difference.
3.  **One Side is Bigger (m:1)**: Use `on()` **plus** `group_left/right`. 
    *   *Note: If `group_` is present, `on()` or `ignoring()` MUST be present to build the bridge.*

> **Pro Tip:**
> - Use **`group_left`** if the side with **higher granularity** (more series) is on the **Left**.
> - Use **`group_right`** if the side with **higher granularity** is on the **Right**.

---
