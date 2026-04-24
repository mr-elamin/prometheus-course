# Prometheus Naming Conventions & Suffixes

In Prometheus, certain suffixes are **Standardized** (built into the code) and others are **Best Practices** (industry standards).

---

## 1. The "Built-in" Standards (Required by Prometheus)

If your application uses a **Histogram** or a **Summary** type, Prometheus and its client libraries **force** these suffixes. They are logically linked together.

| Suffix | Metric Type | Meaning |
| :--- | :--- | :--- |
| **`_count`** | Histogram/Summary | The total number of events observed (a Counter). |
| **`_sum`** | Histogram/Summary | The total sum of all observed values (a Counter). |
| **`_bucket`** | Histogram | The counts for specific ranges (e.g., "how many took < 0.5s"). |

> **Crucial Rule:** When you see these three with the same base name, they are a **family**. You can perform math between them because their labels (except for `le` in buckets) usually match.

---

## 2. The "Best Practice" Standards (The `_total` Rule)

While Prometheus allows any name, the most important convention is the **Counter naming rule**:

### Every Counter should end in `_total`.
*   **Good:** `http_requests_total`
*   **Bad:** `http_requests`, `num_requests`, `request_count`

**Why?** It makes it immediate clear that the metric is a "forever-increasing odometer" and that you should probably use `rate()` or `increase()` on it.

---

## 3. Standard Unit Suffixes

Prometheus always prefers **Base Units** (not MB, not ms, not hours). Use the plural form of the unit as a suffix.

| Suffix | Meaning | Example |
| :--- | :--- | :--- |
| **`_seconds`** | Time | `api_request_duration_seconds` |
| **`_bytes`** | Size/Memory | `node_memory_usage_bytes` |
| **`_celsius`** | Temperature | `datacenter_temperature_celsius` |
| **`_ratio`** | Percentages (0..1) | `cpu_usage_ratio` |

---

## 4. Common Metadata Suffixes

### `_info` — Label-only metrics
Sometimes you want to export information that doesn't have a value (like a version number or a build date). We use a fake counter that is always `1`.
*   **Metric:** `software_version_info{version="1.2.3", hardware="x86"}`
*   **Value:** `1`

### `_created` — Startup Timestamps
Usually added by client libraries to show when a specific series was first initialized. Useful for calculating "uptime" per series.

---

## 5. What about `_num`?

You asked about **`_num`**. Actually, `_num` is **not** a standard Prometheus suffix.
- Usually, if you have a count of something, you should use `_total` (if it's a counter) or just the plural name (if it's a gauge).

**Example:**
- **Counter:** `errors_total` (NOT `num_errors`)
- **Gauge:** `running_containers` (NOT `num_containers`)

---

## 6. Summary Reference Table

| If you see... | It is probably a... | You should use... |
| :--- | :--- | :--- |
| **`..._total`** | Counter | `rate()` |
| **`..._sum`** | Part of a Histogram | Math with `_count` |
| **`..._seconds`** | Time measurement | `rate()` or `histogram_quantile` |
| **`..._bytes`** | Memory/Disk size | Division by `1024^3` for GB |
| **`..._info`** | Metadata | `group_left` to join strings |

