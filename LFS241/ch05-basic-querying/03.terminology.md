# Prometheus Terminology: Series, Vectors, and Samples

To understand PromQL, you must understand how Prometheus stores data. It is like a massive spreadsheet where every row is a "Time Series."

---

## 1. What is a "Time Series"?
A **Time Series** is a unique stream of data points identified by a **Metric Name** and a specific set of **Labels**.

**Definition of a single Series:**
`metric_name` + `{label1="value1", label2="value2"}`

If you change even **one** label value, it becomes a completely different series. 

**Example from your data:**
1. `demo_cpu_usage_seconds_total{instance="d1", mode="idle"}` ⬅️ Series A
2. `demo_cpu_usage_seconds_total{instance="d1", mode="user"}` ⬅️ Series B
3. `demo_cpu_usage_seconds_total{instance="d2", mode="idle"}` ⬅️ Series C

---

## 2. Why did `count()` return 9?

Yes, your math is exactly correct! Prometheus creates a new series for every **unique combination** of labels.

**The "Cartesian Product" Math:**
- 3 Instances (`d1`, `d2`, `d3`)
- 3 Modes (`idle`, `system`, `user`)
- 1 Job (`demo`)

$$3 \times 3 \times 1 = 9 \text{ unique series}$$

When you run `count(demo_cpu_usage_seconds_total)`, you are asking: **"How many unique rows (series) currently exist for this metric name?"** The answer is 9.

---

## 3. What is a "Vector"?

In PromQL, a **Vector** is just a **collection of series**. Think of it as a "Result Set."

### A. Instant Vector
A set of time series where every series has exactly **one** data point (the most recent one).
*   **Query:** `demo_cpu_usage_seconds_total` (Returns 9 current values).
*   **Analogy:** A "Snapshot" of right now.

### B. Range Vector
A set of time series where every series contains a **list of values** over time.
*   **Query:** `demo_cpu_usage_seconds_total[5m]` (Returns 9 series, each containing many dots from the last 5 minutes).
*   **Analogy:** A "History Book."

---

## 4. What is a "Sample"?

A **Sample** is a single piece of data in the stream. It consists of:
1.  **A Timestamp:** (e.g., `1740571200`)
2.  **A Value:** (e.g., `77263.1`)

**The Hierarchy:**
- **Sample:** One dot on a graph.
- **Series:** A line on a graph (made of many samples).
- **Vector:** The entire graph (made of many lines).

---

## 5. Summary Table

| Term | Analogy | PromQL Example |
| :--- | :--- | :--- |
| **Label** | A property/category | `mode="idle"` |
| **Series** | A single row in a DB | `metric{label="..."}` |
| **Sample** | A single cell in a DB | `77263.1` (at a specific time) |
| **Instant Vector** | Current Snapshot | `metric` |
| **Range Vector** | History | `metric[5m]` |
| **Cardinality** | Total # of series | 9 (in your example) |
