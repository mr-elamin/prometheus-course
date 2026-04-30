# Prometheus Gauge Metrics: Analyzing Trends and Forecasting

While `rate()` and `irate()` are designed for **Counters** (values that only increase), they should never be used for **Gauges**. Gauges represent values that can go up and down (like Temperature, Memory, or Disk Space). If you use `rate()` on a Gauge and the value drops (e.g., memory being freed), Prometheus will interpret it as a "counter reset" and produce crazy, incorrect numbers.

For Gauges, we use `delta()`, `deriv()`, and `predict_linear()`. These functions allow us to measure change, trend velocity, and future states.

---

## 1. `delta()` — The Simple Change

Think of `delta()` as a simple subtraction between the start and the end of the time window.

*   **Logic:** $Value_{now} - Value_{start\_of\_window}$.
*   **Query:** `delta(bank_balance[1h])`
*   **Analogy:** "I have $50 more than an hour ago."

| Scenario | 1 Hour Ago | Now | Result | Interpretation |
| :--- | :--- | :--- | :--- | :--- |
| **Gaining** | $100 | $150 | `+50` | You gained $50 total. |
| **Losing** | $100 | $80 | `-20` | You lost $20 total. |

> **The Catch:** `delta()` only looks at the two extreme points. It ignores everything in the middle. If your balance went up to $1,000,000 and then back down to $80 in that hour, `delta()` only sees a 20-dollar loss. It is a "snapshot-to-snapshot" comparison.

### How does `delta()` draw a single dot on the graph?

`delta()` does **not** use Linear Regression at all. The math is simple subtraction:

$$\text{dot value} = Value_{end} - Value_{start}$$

For every point on the graph (every 15-second tick with a `[15m]` window), Prometheus:
1. Looks back 15 minutes and grabs the **first** scraped value.
2. Grabs the **last** scraped value (the current one).
3. Subtracts: $Last - First$.
4. Draws **that single number** as a dot.

Everything in between is completely ignored.

**Example:**
- Window: 12:00:00 → 12:15:00
- First point: `disk_free = 50 GB`
- Last point: `disk_free = 47 GB`
- `delta()` draws a dot at **-3** (lost 3 GB over 15 minutes).

---

## 2. `deriv()` — The Trend Velocity (The Slope)

`deriv()` calculates the "per-second" rate of change using **every single data point** in the window. Instead of a simple subtraction, it finds the **average direction** of the data using **Linear Regression**.

*   **Query:** `deriv(bank_balance[15m])`
*   **Result:** The change per second (velocity).
*   **Analogy:** "Am I slowly bleeding money or quickly earning it?"
    *   `+0.01`: Earning 1 cent every second.
    *   `-500.0`: Losing 500 dollars every second (Emergency!).

### What does Linear Regression produce?

When Prometheus collects all the data points in your window (e.g., 60 points scraped every 15 seconds), it runs Linear Regression on them. The result is the equation of a straight line — the **Line of Best Fit** — that runs through the "cloud" of all those dots:

$$y = mx + b$$

| Symbol | Meaning |
| :---: | :--- |
| $x$ | Time (in seconds) |
| $y$ | The metric value (e.g., disk bytes, temperature) |
| $m$ | **Slope** — how much $y$ changes per 1 second |
| $b$ | **Y-Intercept** — the theoretical value at time zero |

This line is not drawn on the graph as a line. Prometheus extracts one number from it and draws a **single dot**.

### How does `deriv()` turn the equation into a single dot?

`deriv()` stands for **derivative** — the mathematical word for "rate of change." It **only cares about the slope ($m$)**. It completely ignores $b$.

> In $y = mx + b$, the $m$ tells you exactly how much $y$ changes for every 1 second of $x$. That is the answer to: **"How fast is this metric changing right now?"**

**Step-by-step — how one dot is drawn:**
1. Prometheus collects all ~60 points in the `[15m]` window.
2. It runs Linear Regression → gets the line $y = mx + b$.
3. It extracts only $m$ (e.g., $m = -3500$ bytes/sec).
4. It draws a **dot at $-3500$** on the Y-axis at the current timestamp.

**What does a negative dot mean?**
- If `deriv(free_disk_space[15m])` draws a dot at `-3500`, it means: "Free disk space is shrinking at 3,500 bytes per second."
- If it draws a dot at `+0`, the disk usage is flat.
- If it draws a dot at `+5000`, free space is somehow *increasing* at 5,000 bytes/sec.

### Why is `deriv()` better than `delta()`?
`deriv()` is smoother and much more accurate for identifying the *speed* of change. Because it looks at the whole "cloud of points" and fits a line through them, it filters out "noise." A single large spike is just one data point out of 60 — the line of best fit barely moves. With `delta()`, if that spike happens to land on the last scraped point, delta reports it as the "current value" and gives a wildly wrong answer.

---

## 3. `predict_linear()` — The Forecasting "Fortune Teller"

This is arguably the most powerful function for Gauges. It uses the **same Linear Regression as `deriv()`**, but instead of extracting only the slope, it extends the entire line into the future to predict where the metric will be.

*   **The Problem:** You want an alert if your disk will be full in 4 hours. You can't just alert at "90% full" because if it's filling slowly, 90% is safe for days. If it's filling fast, 90% is too late.
*   **The Query:** `predict_linear(free_disk_space[1h], 14400)`
    *   `[1h]`: Analyze the trend of the last hour.
    *   `14400`: Predict where the value will be in 4 hours (14,400 seconds).
*   **Result:** The predicted value. If the result is $\le 0$ for free space, the disk is predicted to be full.

### What does Linear Regression produce? (Same as `deriv()`)

Just like `deriv()`, Prometheus collects all the data points in the `[1h]` window and runs Linear Regression to find the Line of Best Fit:

$$y = mx + b$$

| Symbol | Meaning |
| :---: | :--- |
| $x$ | Time (in seconds) |
| $y$ | The metric value (e.g., free disk bytes) |
| $m$ | Slope — how fast the value is changing per second |
| $b$ | Y-Intercept — the baseline anchor of the line |

### How does `predict_linear()` turn the equation into a single dot?

Unlike `deriv()` which only uses $m$, `predict_linear()` **uses the full equation** $y = mx + b$. It asks: *"If we keep following this line, what will $y$ be at a future time?"*

**Step-by-step — how one dot is drawn:**
1. Prometheus collects all points in the `[1h]` window.
2. It runs Linear Regression → gets the full line $y = mx + b$ (both $m$ and $b$).
3. It calculates a future timestamp: $x_{future} = Timestamp_{now} + t$
   (e.g., for `14400` seconds: $x_{future} = now + 14400$)
4. It **solves the equation** for that future time:
   $$y_{predicted} = m \cdot x_{future} + b$$
5. It draws a **dot at $y_{predicted}$** at the current timestamp on the graph.

**Concrete Example:**
- Disk free space trend from the last hour: $m = -5000$ bytes/sec (losing 5,000 bytes every second).
- Now (Unix time): $x_{now} = 1000000$ seconds.
- Predict 4 hours ahead: $x_{future} = 1000000 + 14400 = 1014400$.
- $b = 500{,}000{,}000$ bytes (the regression intercept).
- Predicted free space: $y = (-5000)(1014400) + 500{,}000{,}000 = -5{,}072{,}000{,}000 + 500{,}000{,}000$
- Since this is **negative**, the dot on the graph will be below zero → **trigger the alert!**

> **Alert Rule Example:**
> ```yaml
> alert: DiskWillBeFullIn4Hours
> expr: predict_linear(node_filesystem_free_bytes[1h], 14400) < 0
> ```
> "Fire an alert if, at the current trend, the disk will be full in under 4 hours."

---

## 4. How the Graph is Drawn: The Sliding Window

When you look at a graph for `deriv(gauge[15m])`, Prometheus doesn't "jump" in 15-minute blocks. If it did, the graph would look like a staircase. Instead, it uses a **Sliding Window**:

1.  **Evaluation Ticks:** The graph has a "step" (e.g., every 15 seconds).
2.  **The Lookback Frame:** At every 15-second tick, Prometheus reaches back exactly 15 minutes.
3.  **The Point Cloud:** It collects all points in that 15m frame (e.g., 60 points if scraping is every 15s).
4.  **Math to Dot:** It performs the Linear Regression on those 60 points to find the slope.
5.  **Plotting:** It draws that one slope value as a single dot on the graph.
6.  **Sliding forward:** 15 seconds later, the "frame" slides forward. One new point enters, one old point leaves. Prometheus re-calculates and draws the next dot.

This sliding motion creates a smooth, continuous line that shows the **speed of change** changing in real-time.

---

## 5. Deep Dive: The Statistics of Linear Regression

### 5.1 What is a "Line of Best Fit"?

Imagine Prometheus has collected 5 temperature readings over the last 5 seconds:

| Time ($x$, seconds) | Temperature ($y$, °C) |
| :---: | :---: |
| 1 | 20 |
| 2 | 22 |
| 3 | 21 |
| 4 | 24 |
| 5 | 23 |

If you plot these 5 points on a graph, they won't fall on a perfect line — they scatter a little due to noise. **Linear Regression** finds the single straight line that passes as close as possible to *all* of them simultaneously. This is called the **Line of Best Fit**.

---

### 5.2 The Equation of the Line: $y = mx + b$

The line is described by this equation:

$$y = mx + b$$

| Symbol | Name | Meaning in Prometheus |
| :---: | :--- | :--- |
| $x$ | Input (time) | Unix timestamp in seconds |
| $y$ | Output (value) | The metric (temperature, bytes, etc.) |
| $m$ | **Slope** | How much $y$ changes per 1 second |
| $b$ | **Y-Intercept** | The value of the $y$ at $x = 0$ (theoretical "time zero") |

The **Slope ($m$)** is the most important number. If $m = 5$, the metric grows by 5 units every second. If $m = -100$, it shrinks by 100 units every second.

---

### 5.3 The Goal: Minimizing the Error

The "error" for any single data point is the vertical distance between the actual point and the predicted line:

$$\text{error}_i = y_i - (mx_i + b)$$

This is called the **Residual**. A positive residual means the point is above the line; negative means below.

Ordinary Least Squares (OLS) finds the $m$ and $b$ that minimize the **sum of all squared residuals**:

$$\text{Minimize:} \quad \sum_{i=1}^{n} (y_i - mx_i - b)^2$$

Squaring serves two purposes:
1. It makes all errors positive (so negative and positive errors don't cancel out).
2. It penalizes large errors much more than small ones (a point far from the line is penalized heavily).

---

### 5.4 The Formulas for $m$ and $b$

By solving the minimization problem mathematically, we get these two formulas.

#### Step 1 — Calculate the Averages:

$$\bar{x} = \frac{\sum x_i}{n}, \quad \bar{y} = \frac{\sum y_i}{n}$$

These are the average time and the average value across all $n$ data points in the window.

#### Step 2 — Calculate the Slope ($m$):

$$m = \frac{\sum_{i=1}^{n} (x_i - \bar{x})(y_i - \bar{y})}{\sum_{i=1}^{n} (x_i - \bar{x})^2}$$

*   **Numerator** $\sum (x_i - \bar{x})(y_i - \bar{y})$ is called the **Covariance**. It measures whether $x$ and $y$ move in the same direction (positive) or opposite directions (negative).
*   **Denominator** $\sum (x_i - \bar{x})^2$ is called the **Variance** of time. It measures how spread out the time values are.

> **Intuition:** Covariance divided by Variance = "How much does the *value* move, relative to how much *time* moves?" — That is exactly the slope, i.e., change per second.

#### Step 3 — Calculate the Intercept ($b$):

Once $m$ is known, we know the line must pass through the center point $(\bar{x}, \bar{y})$. Substituting into $y = mx + b$:

$$b = \bar{y} - m\bar{x}$$

---

### 5.5 Worked Numerical Example

Let's use the 5 temperature points from above:

| Point $i$ | $x_i$ (time) | $y_i$ (temp) |
| :---: | :---: | :---: |
| 1 | 1 | 20 |
| 2 | 2 | 22 |
| 3 | 3 | 21 |
| 4 | 4 | 24 |
| 5 | 5 | 23 |

**Step 1 — Averages:**

$$\bar{x} = \frac{1+2+3+4+5}{5} = 3, \quad \bar{y} = \frac{20+22+21+24+23}{5} = 22$$

**Step 2 — Build the table for $m$:**

| $i$ | $x_i - \bar{x}$ | $y_i - \bar{y}$ | $(x_i-\bar{x})(y_i-\bar{y})$ | $(x_i-\bar{x})^2$ |
| :---: | :---: | :---: | :---: | :---: |
| 1 | $1-3 = -2$ | $20-22 = -2$ | $(-2)(-2) = +4$ | $4$ |
| 2 | $2-3 = -1$ | $22-22 = 0$ | $(-1)(0) = 0$ | $1$ |
| 3 | $3-3 = 0$ | $21-22 = -1$ | $(0)(-1) = 0$ | $0$ |
| 4 | $4-3 = +1$ | $24-22 = +2$ | $(1)(2) = +2$ | $1$ |
| 5 | $5-3 = +2$ | $23-22 = +1$ | $(2)(1) = +2$ | $4$ |
| | | **Sum:** | **8** | **10** |

$$m = \frac{8}{10} = 0.8 \text{ °C/second}$$

**Step 3 — Calculate $b$:**

$$b = \bar{y} - m\bar{x} = 22 - (0.8 \times 3) = 22 - 2.4 = 19.6$$

**The Final Line of Best Fit:**

$$y = 0.8x + 19.6$$

**Verification** — At $x = 3$: $y = 0.8(3) + 19.6 = 2.4 + 19.6 = 22$ ✓ (passes through the average)

---

### 5.6 What Prometheus Does With This Equation

#### For `deriv()`:
Prometheus **only needs $m$**. It ignores $b$ entirely.

In our example, `deriv()` would draw a dot at **0.8** on the Y-axis.
> "This sensor's temperature is rising at 0.8 degrees per second."

#### For `predict_linear(..., t)`:
Prometheus uses **both $m$ and $b$**, and plugs in a future time:

$$y_{predicted} = m \cdot (x_{now} + t) + b$$

Example: At $x_{now} = 5$ seconds, predict 10 seconds into the future ($t = 10$):

$$y_{predicted} = 0.8 \cdot (5 + 10) + 19.6 = 0.8 \times 15 + 19.6 = 12 + 19.6 = 31.6 \text{ °C}$$

> "If this trend continues, the temperature will be 31.6°C in 10 seconds."

---

### 5.7 Why Not Just Use `delta()` (End Minus Start)?

Let's compare both methods on the same 5-point dataset if we add a **spike** at point 3 (a noisy reading):

| Point | $x_i$ | $y_i$ (normal) | $y_i$ (with spike) |
| :---: | :---: | :---: | :---: |
| 1 | 1 | 20 | 20 |
| 2 | 2 | 22 | 22 |
| 3 | 3 | 21 | **90** ← noisy spike |
| 4 | 4 | 24 | 24 |
| 5 | 5 | 23 | 23 |

*   **`delta()`**: $23 - 20 = +3$ for normal data. Still $23 - 20 = +3$ for spiked data. It gets lucky *this time* because it picks the start and end only. But if the spike happened at point 5, it would report $90 - 20 = +70$! Completely wrong.
*   **`deriv()` (Linear Regression)**: The spike at point 3 becomes just one out of 5 data points. The line of best fit is pulled slightly upward but smoothed out by all other points. It won't blindly report the spike as the "trend."

**Key takeaway:** Linear Regression is *noise-resistant*. The more points in the window, the harder it is for a single spike to throw off the result.

---

### 5.8 Crossing the Zero Line: Negative Y-Axis

A common point of confusion is whether a graph can go "below the X-axis" into negative values.

*   **The Gauge (Raw Data):** Physical metrics like Disk Space, Memory, or Temperature are almost always positive. You can't have "negative 10 GB" of files or "negative 500" users.
*   **The Function (`deriv` / `delta`):** These do **not** measure the metric itself; they measure the **change**. Change can absolutely be negative.

#### Example: `deriv(node_filesystem_free_bytes[15m])`
1.  **Disk is filling up:** The free space is *decreasing*. The mathematical slope ($m$) is **negative**. Prometheus will plot the dot **below the 0 line** (e.g., at -5,000,000 bytes/sec).
2.  **Disk is being cleared:** You delete a large log file. The free space *increases*. The slope ($m$) is **positive**. Prometheus plots the dot **above the 0 line**.
3.  **Disk is idle:** No files are being written or deleted. The slope ($m$) is **zero**. The graph sits exactly **on the 0 line**.

> **Note:** If your disk usage graph only goes up and down but stays above zero, you are likely looking at the **gauge** itself (the current size) or the **growth rate of used space** while the disk is constantly filling.

---

## 6. Aggregation: Combining Multiple Lines into One

By default, Prometheus draws a separate line for every unique combination of labels (e.g., every `node`, every `instance`, every `namespace`). To combine them into one line, you use **Aggregation Operators**.

### 6.1 `sum()` and the `by` Clause

If you have 10 nodes and you want to see the total number of running containers across the whole cluster, you "aggregate" them by the labels you care about.

**The Logic:**
- **Keep:** `job`, `container_state`
- **Discard:** `node`, `instance`, `endpoint`, etc.

**The Query:**
```promql
sum(kubelet_running_containers{job="kubelet"}) by (job, container_state)
```

### 6.2 Aggregating Functions like `deriv()`

When you want to see the **trend of the total**, you apply `sum()` to the result of your function.

**The Query:**
```promql
sum(deriv(kubelet_running_containers{job="kubelet"}[15m])) by (job, container_state)
```

**How Prometheus calculates this:**
1.  **Windowing:** It looks back 15m for **every single series** (every node).
2.  **Regression:** It calculates $y = mx+b$ for every node individually.
3.  **Extraction:** It gets the slope ($m$) for every node.
4.  **Summation:** It adds all those $m$ values together based on the `container_state`.
5.  **Plotting:** It draws **one line** representing the cluster-wide "speed of container change."

> **Tip:** If the line is at `0`, it means the total number of containers in the cluster is perfectly stable. If it's at `+2`, it means you are gaining 2 containers per second cluster-wide.

---

## Summary Table

| Function | Statistical Method | Part of $y=mx+b$ Used | What the "Dot" Represents | Best Used For |
| :--- | :--- | :---: | :--- | :--- |
| **`delta()`** | End minus Start | None (no regression) | Total net change in the window. | Simple "before vs after" comparisons. |
| **`deriv()`** | OLS Linear Regression | $m$ only (Slope) | Speed of change per second. | Detecting fast drops or climbs in real-time. |
| **`predict_linear()`** | OLS Linear Regression | Full $mx + b$ | Estimated future value. | Capacity planning and early-warning alerts. |

### The Golden Rule:
*   **Counters** (total requests, total bytes sent) $\rightarrow$ Use **`rate()`** / **`irate()`**.
*   **Gauges** (memory, CPU, disk space, temperature) $\rightarrow$ Use **`delta()`** / **`deriv()`** / **`predict_linear()`**.
