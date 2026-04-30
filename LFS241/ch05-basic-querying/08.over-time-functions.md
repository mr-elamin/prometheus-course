# Aggregation: Across Space vs. Across Time

In Prometheus, there are two ways to "combine" numbers. Beginners often confuse them, but they solve completely different problems.

---

## 1. Across SPACE (Instant Vector Aggregation)
**Keywords:** `sum()`, `max()`, `min()`, `avg()`
**Input:** Multiple different series (lines) without historical period.
**Result:** One single series. (Agregate the space of differnt dimensions in a single dimension)

**The Goal:** You have 32 CPU cores, but you want **one single number** for your whole machine.
**Query:** `sum(node_cpu_seconds_total)`
- This takes 32 separate numbers *at one specific moment* and adds them together.
- It "collapses" many items into one.

---

## 2. Across TIME (Range Vector Aggregation)
**Keywords:** `sum_over_time()`, `max_over_time()`, `min_over_time()`, `avg_over_time()`
**Input:** One single series (line) with a historical period `[...]`.
**Result:** One single number (representing that history). (Agregate the history into a sinle number)

**The Goal:** You want to know the **highest temperature** a server reached in the last hour.
**Query:** `max_over_time(node_hwmon_temp_celsius[1h])`
- This looks at the "History Book" for **one** sensor.
- It finds the biggest dot in that 1-hour window.

---

## 3. Comparison Table

| Feature | `avg()` | `avg_over_time()` |
| :--- | :--- | :--- |
| **Input Type** | Instant Vector (No `[]`) | Range Vector (Must have `[]`) |
| **Think of it as...** | A **Vertical** slice (All servers now). | A **Horizontal** slice (One server over 1h). |
| **Example** | "Avg CPU of **all** 10 servers." | "Avg CPU of **one** server today." |
| **Syntax** | `avg(metric)` | `avg_over_time(metric[5m])` |

---

## 4. Can you use them together?
**YES.** This is common for advanced dashboards.

**Scenario:** Find the maximum "Average Cluster Temperature" that happened in the last 24 hours.
**Query:** 
`max_over_time( avg(node_hwmon_temp_celsius)[24h:1m] )`
1.  **`avg(...)`**: Calculates the average temp across all servers *right now*.
2.  **`max_over_time(...[24h])`**: Finds the highest that "average" ever went in a day.

---

## 5. Summary Reference

| Function | Best used for... |
| :--- | :--- |
| **`avg_over_time`** | Smoothing out a "spiky" graph. |
| **`max_over_time`** | Finding the "Peak" of a counter or gauge. |
| **`sum_over_time`** | Rarely used (use `increase()` or `rate()` for counters instead). |
| **`count_over_time`**| Counting how many samples (dots) exist in the database. |

**Rule of Thumb:** 
- If you use `[]`, you MUST use an `_over_time` function (or `rate`/`irate`/`increase`).
- If you don't use `[]`, you use the standard `sum`/`avg`/`max`.
