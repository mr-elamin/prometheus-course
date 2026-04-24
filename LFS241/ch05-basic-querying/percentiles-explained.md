# Understanding Percentiles (P50, P95, P99)

Averages are often "liars." If you have one extremely slow user, they will pull the average up and make your system look slow for everyone. Conversely, if most users are fast but a few are extremely slow, the average might look "okay," hiding the fact that some people have a terrible experience.

**Percentiles** solve this by telling you the **maximum value** that a certain percentage of your users experience.

---

## 1. The "Bill Gates" Problem (Why Averages Fail)

Imagine a bar with 10 people. Each person earns **$50,000/year**.
- **Average:** $50,000.
- **Reality:** Everyone is middle class.

Now, **Bill Gates** walks into the bar. Bill Gates earns **$1 billion/year**.
- **The New Average:** ~ $91 million/year.
- **The Lie:** The average says everyone in the bar is a multi-millionaire. In reality, 10 people are still earning $50,000.

**Percentiles** would show the truth:
- **P90:** $50,000 (90% of the people earn $50k or less).
- **P99:** $1 billion (The top 1% is the outlier).

---

## 2. Common Percentiles in Tech

### P50 (The Median)
The middle value. 50% of your users are faster than this, and 50% are slower.
- **Analogy:** The "Typical" user experience.

### P90
90% of requests are faster than this value. 10% are slower.
- **Purpose:** A good look at "generally slow" performance.

### P95
95% of requests are faster than this. Only 5% are slower.
- **Purpose:** Often used for **SLO (Service Level Objectives)**. "95% of our users must load the page in under 2 seconds."

### P99
99% of requests are faster than this. **Only 1% of users** are experiencing this slowness.
- **Purpose:** This is the "Tail Latency." It represents your absolute worst-case scenario. Even if it's only 1%, if you have 1 million users, that is **10,000 people** having a terrible experience.

---

## 3. How to read a P99 Graph

If your graph for `P99 Latency` shows **5 seconds**:
> "99% of our users see a response in *less* than 5 seconds. But the unluckiest 1% are waiting *more* than 5 seconds."

---

## 4. How Prometheus calculates Percentiles

To calculate percentiles, Prometheus needs **Histograms** (the buckets we talked about earlier). It uses a special function:

```promql
histogram_quantile(0.99, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))
```

| Part | Meaning |
| :--- | :--- |
| **`0.99`** | The percentile you want (0.99 = P99, 0.5 = P50). |
| **`le`** | Stands for "Less than or Equal to." This is the label that defines the buckets. |
| **`sum by (le)`** | Combines the buckets from all your servers together. |

---

## 5. Summary Table

| Metric | Metric Term | Meaning | Focus |
| :--- | :--- | :--- | :--- |
| **Average** | Mean | Total Time / Total Requests | The "Idealized" middle. |
| **P50** | Median | The literal middle point. | The "Typical" user. |
| **P95** | 95th Percentile | Max time for 95% of users. | Professional Standard. |
| **P99** | 99th Percentile | Max time for 99% of users. | The Worst Case (Tail). |
