# Understanding "Staleness" in Prometheus

In Prometheus, **Staleness** is how the system handles data that has "gone missing." It is the difference between a value being **Zero** and a value being **Gone**.

---

## 1. The 5-Minute Rule
By default, Prometheus will continue to show you the "last known value" of a metric for up to **5 minutes** after it stops receiving new data.

- **Fresh:** Data was scraped in the last 2 minutes.
- **Stale:** No new data has arrived for more than 5 minutes.
- **Result:** After 5 minutes, Prometheus "drops" the series from your graph entirely. It won't show `0`; it will show **nothing** (Empty).

---

## 2. Why does Staleness happen?

There are three main reasons a metric becomes stale:

### A. The Target is Down
If your `node-exporter` container crashes, it stops sending metrics. 
1. Prometheus tries to scrape, but fails.
2. For 5 minutes, it shows the **last recorded** disk/RAM values so your graph doesn't instantly vanish.
3. After 5 minutes, it marks the series as **Stale** and it disappears.

### B. The Metric is Deleted
If you unmount a USB drive, the metric `node_filesystem_size_bytes{mountpoint="/media/usb"}` simply stops existing. Prometheus sees it is gone and marks it stale.

### C. The Scrape Interval is too slow
If you tell Prometheus to scrape every 10 minutes, but it only keeps data for 5 minutes, your metric will constantly "flicker" in and out of existence.

---

## 3. Difference: 0 vs. NaN (Stale)

It is very important to know the difference:
- **Value = `0`**: The thing exists, and it is currently at zero (e.g., `0% CPU`).
- **Value = `Stale`**: We have no idea what the value is because the sensor/exporter is gone.

---

## 4. How to detect Staleness?

### A. Real-time Detection
The best way to see if a series has gone stale because a target died is to use the `up` metric:
`up{job="node"} == 0`
*This tells you the exporter is offline **right now**.*

### B. Historical Detection (Did it go stale in the past?)
You cannot use `== 0` with a Range Vector like `up[5m] == 0` because operators only work on single numbers (Instant Vectors), not a list of dots.

To find out if a job **went stale** in the last hour, use these functions:

| Goal | Query | Explanation |
| :--- | :--- | :--- |
| **Count failures** | `count_over_time((up == 0)[1h:])` | Counts how many times the exporter was "Down" in the last hour. |
| **Find Gaps** | `absent(up{job="node"})` | Returns "1" if the series has completely disappeared (gone stale). |
| **Check Health %** | `avg_over_time(up[1h])` | If the result is `0.9`, it means the job was Up 90% of the time and Stale/Down 10% of the time. |

---

## 5. Retention: Does the data disappear from the database?

**NO.** This is the most important thing to grasp:
- **Staleness** is about the **Present** (is the data arriving *now*?).
- **Retention** is about the **Past** (how long do we keep old data on the disk?).

### How long does Prometheus keep data?
By default, Prometheus retains data for **15 days**. 
- After 15 days, it deletes the oldest data to save disk space.
- You can change this using the `--storage.tsdb.retention.time` flag (e.g., `30d` or `1y`).

### When a metric becomes stale, do we lose the history?
- **No.** If your server crashes at 2:00 PM and comes back at 2:10 PM, the data from 1:59 PM is **still in the database**.
- You will see a **gap** in your graph from 2:00 to 2:10, but the "Fresh" data at 2:10 will simply continue the timeline. Prometheus does **not** "start fresh" by deleting history.

---

## 5. What is the "Lookback Delta"?

Imagine you have a **Flashlight** (the Lookback Delta) and you are looking at a **Timeline** of dots (samples).

- Every 15 seconds, a new dot is added.
- The **Lookback Delta** is a 5-minute wide beam of light that you shine on the timeline.
- **Why do we need it?** If you query Prometheus *exactly* between two dots (at 16 seconds), Prometheus needs to decide: "What value should I show?"
- **The Logic:** Prometheus shines its 5-minute flashlight **backwards** from the current time. It finds the most recent dot within that 5-minute beam and shows that value.
- **The Staleness Link:** If the 5-minute beam of light shines backwards and **finds no dots** (because the server has been down for 6 minutes), it says "Stale" and shows nothing.

---

## 6. Summary Reference

| Term | Meaning |
| :--- | :--- |
| **Active** | Currently being scraped and updated. |
| **Stale** | No data for > 5 minutes; removed from results. |
| **Lookback Delta** | The technical name for the 5-minute timeout. |

**Tip:** If you see a line on your Grafana graph suddenly "break" or stop, it has likely become **Stale**.
