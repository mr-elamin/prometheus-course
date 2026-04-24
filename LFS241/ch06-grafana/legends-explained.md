# Understanding Graph Legends in Prometheus & Grafana

The **Legend** is the map of your visualization. It tells you exactly which line or bar corresponds to which specific set of labels in your data. (مفتاح الرسم البياني)

---

## 1. What is a Legend?

In Prometheus, a single query often returns **multiple time series**. 
- **Example Query:** `up{job="node_exporter"}`
- **The Problem:** If you have 50 servers, you will see 50 lines on the graph. Without a legend, you won't know which line is `server-01` and which is `server-50`.

The legend lists the **labels** for each series to identify them.

---

## 2. Raw Prometheus Legends (The Default)

By default, Prometheus (and Grafana) will show the full set of labels as the legend:
`{id="1", instance="172.17.0.1:9100", job="node_exporter"}`

**Why this is bad:**
1. It is very long and clutters the screen.
2. Most of the information (like `job="node_exporter"`) might be the same for every line, making it useless to repeat.

---

## 3. Customizing Legends (The "Legend Format")

In Grafana or the Prometheus expression browser, you can use **Legend Templates** to make the labels human-readable.

### The Syntax: `{{label_name}}`

| Template | Resulting Legend |
| :--- | :--- |
| `{{instance}}` | `172.17.0.1:9100` |
| `Server: {{instance}}` | `Server: 172.17.0.1:9100` |
| `{{job}} - {{mode}}` | `node - idle` |

---

## 4. Best Practices for Legends

### A. Remove the "Noise"
If all your series have `env="production"`, do not include `{{env}}` in the legend. It doesn't help distinguish the lines.

### B. Use Multi-dimensional Labels
If you are graphing CPU usage by core and by mode, your legend should probably look like:
`Core {{cpu}}: {{mode}}`
**Result:** `Core 0: idle`, `Core 0: system`, `Core 1: idle`...

### C. The Legend Table (Grafana)
In Grafana, the legend can be more than just a list of names. You can turn on **Stat Columns**:
- **Min / Max / Avg:** Shows the calculation for that specific line next to its name.
- **Current:** Shows the very latest value.

---

## 5. Summary Reference

| Term | Meaning |
| :--- | :--- |
| **Legend** | The text identifying each unique time series. |
| **Template** | Using `{{label}}` to rename the legend. |
| **Series** | One individual item/line in the legend. |

**Tip:** If you see "Legend" in a Grafana panel settings, look for the **"Legend Format"** input box to clean up those long `{...}` strings!
