# Lab 11.5: Offsetting Data - The Time Travel Modifier

In the PCA exam, you will likely encounter questions about comparing current data to the past. This is done using the `offset` modifier.

---

## 1. What is the `offset` Modifier?
The `offset` modifier allows you to shift the time range of a vector (Instant or Range) into the past. 

**Example**: Get the request rate as it was **1 hour ago**:
```promql
rate(http_request_total[5m] offset 1h)
```

---

## 2. Comparing "Now" to "Then" (Ratios & Differences)
This is the most powerful use case for `offset`. It helps you detect abnormal spikes or drops by comparing today's traffic to last week's traffic.

### The "A/B Comparison" Pattern:
Calculate the ratio between the current rate and the rate starting one week ago:
```promql
# Rate NOW divided by Rate 7 DAYS AGO
rate(http_requests_total[5m]) 
/ 
rate(http_requests_total[5m] offset 7d)
```
*   **Result = 1.0**: Traffic is exactly the same as last week.
*   **Result > 1.0**: Traffic has increased.
*   **Result < 1.0**: Traffic has decreased (potential outage).

---

## 3. Placement Rules (Where does it go?)
The `offset` modifier is very strict about its position in the query.

| ✅ CORRECT | ❌ INCORRECT |
| :--- | :--- |
| `metric{label="val"}[5m] offset 1h` | `sum(metric) offset 1h` |
| `metric offset 1h` | `(metric1 + metric2) offset 1h` |

**Rule**: It must follow an **Instant Vector** or a **Range Vector** directly. You cannot apply it to an entire formula results.

---

## 4. Negative Offset (Looking into the Future?)
By default, `offset` only looks backward. However, if your Prometheus has **Experimental PromQL** enabled, you might see `@ <timestamp>` or negative offsets, but for the **PCA Exam**, stick to positive values like `1h`, `5m`, `7d`.

---

## 5. Summary Table for the Exam

| Goal | Expression Pattern |
| :--- | :--- |
| **Shift 1 hour back** | `metric offset 1h` |
| **Shift Range 5 mins back** | `metric[1m] offset 5m` |
| **Percentage Change** | `(now - then) / then * 100` |

### Calculation Example:
If you want to find the **difference** in memory usage compared to 24 hours ago:
```promql
node_memory_Active_bytes - node_memory_Active_bytes offset 24h
```
*(If the result is positive, memory usage is growing!)*
