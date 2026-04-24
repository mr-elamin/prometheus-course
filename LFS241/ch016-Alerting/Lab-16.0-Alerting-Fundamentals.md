# Chapter 16: Alerting (PCA Exam Guide)

## 1. Alerting Architecture
Alerting in the Prometheus ecosystem is separated into two components:
1. **Prometheus Server**: Evaluates PromQL rules periodically and sends "firing" signals to Alertmanager.
2. **Alertmanager**: Receives signals from Prometheus, deduplicates, groups, silences, and routes them to external systems (Slack, Email, PagerDuty, Webhooks).

### Alerting Philosophy (Best Practices)
- Alert on **Symptoms** (e.g., High Latency, 500 error rates, availablity).
- **Do NOT** alert on **Causes** (e.g., High CPU) unless it is actionable (e.g., there is something that can be done to remedy the problem) or poses imminent danger (e.g., disk running full in several hours).
- Avoid noisy alerts to prevent "alert fatigue."

---

## 2. Core Alertmanager Features
- **Routes**: The core of the AM config. It routes alerts based on labels. Hierarchical routes allow overriding parent defaults (e.g., route all `database` alerts to DB Team, but override to `DB Pager` if `severity=critical`).
- **Grouping**: Compress multiple related alerts into a single notification (`group_by: [alertname, cluster, service]`).
- **Silences**: Pause notifications for a specific time window via the UI/API (useful for maintenance or ongoing known outages).
- **Inhibition**: Suppress certain alerts if a "parent" alert is already firing (e.g., If the Database is down, inhibit all "Service cannot reach DB" alerts).
- **Templating**: Customize the HTML/Text of emails or Slack messages using Go templates.

---

## 3. High Availability (HA) Alertmanager

### How it Works (The Gossip Protocol)
Unlike Prometheus itself or typical distributed databases (which use consensus algorithms like Raft/Paxos), **Alertmanager HA optimizes for availability over consistency** (At-Least-Once Delivery). 

- **The Flow**:
  1. Prometheus sends the exact same alert to **all** Alertmanager cluster nodes (e.g., `am-one` and `am-two`).
  2. The AM instances establish an **Ordering** among themselves.
  3. They wait progressively longer (based on their order) before sending out the notification.
  4. They use a **Gossip Protocol** to tell each other: *"Hey, I just sent this notification!"*
  5. The other instances hear the gossip and cancel their pending notifications.

### The Degraded Case
If `am-one` and `am-two` suffer a network split (split-brain) and can't gossip:
- Both will eventually time out and send the notification.
- **Result**: You receive the alert twice. 
- **PCA Principle**: Receiving duplicate alerts is far better than receiving *no* alerts in a degraded state.

---

## 4. Lab 16 Recap

1. **Webhook Receiver**: Deployed a python script to simulate an external service (like PagerDuty) receiving alerts via JSON payloads.
2. **Alerting Rules (`alerting_rules.yml`)**: You wrote an alerting rule in PromQL that triggers if the ratio of 5xx errors to total requests exceeds 0.5% for more than 30 seconds (`for: 30s`).
3. **Alertmanager Configuration (`alertmanager.yml`)**: You defined a `group_wait` of 30s to collect multiple alerts before sending the first batch.
---

## 5. Deep Dive: Routing & Grouping Logic

### 1. What does Prometheus send?
Prometheus sends alerts as a POST request with a JSON body. Each alert contains **Labels** (identifying the alert) and **Annotations** (extra info like summaries/descriptions).

**Example Payload from Prometheus to Alertmanager:**
```json
[
  {
    "labels": {
      "alertname": "HighLatency",
      "cluster": "prod-us",
      "instance": "web-01",
      "severity": "critical"
    },
    "annotations": {
      "summary": "Latency is high on web-01",
      "description": "The 99th percentile latency is 1.5s."
    },
    "startsAt": "2024-04-19T10:00:00Z"
  }
]
```

### 2. `group_by: ['alertname', 'cluster']`
This list defines the **Unique Identity** of a group. 

*   **Logic**: It acts like a **Primary Key** in a database. 
*   **And (&&) Logic**: All labels in the list are used to form the group key.
*   **Separation**: 
    - Alert A: `{alertname="HighCPU", cluster="Prod"}` -> **Group 1**
    - Alert B: `{alertname="HighCPU", cluster="Dev"}`  -> **Group 2** (Different cluster)
    - Alert C: `{alertname="DiskFull", cluster="Prod"}` -> **Group 3** (Different alertname)
    - Alert D: `{alertname="HighCPU", cluster="Prod"}` -> **Group 1** (Same Alert A, put on the same Group 1)

### 3. The Timing Intervals (The Alert Pipeline)

#### `group_wait: 30s` (The "Buffering" phase)
When the *first* alert of a new group arrives, Alertmanager waits `30s`. 
- **Goal**: Collect more alerts that belong to the **same group**.
- **Crucial Note**: `group_wait` only happens **once** for the lifetime of a group (when it transitions from non-existent to firing). It does **not** repeat after the `group_interval`.

#### `group_interval: 5m` (The "Status Update" phase)
Once a group is already "active" (buffering ended and first notification sent), Alertmanager checks every `5m`.
- **If something changed**: (new alerts added or some resolved), it sends an update **immediately** at that 5m tick. It does **not** wait an additional 30s.
- **If nothing changed**: It checks if `repeat_interval` has passed.

#### `repeat_interval: 4h` (The "Reminder" phase)
If a group is still firing and **nothing has changed** for `4h`:
- **Result**: Re-send the last notification as a reminder. This repeats every 4 hours until the group is resolved.

---

### 5. Timed Lifecycle Example (The "Group 1" Journey)

Your example is mostly correct and very logical! I've refined it slightly to match exactly how the Go logs in Alertmanager would look.

| Time | Event | Alertmanager Logic | Resulting Notification |
| :--- | :--- | :--- | :--- |
| **0s** | **Alert A** `{instance="web01"}` arrives. | **Group 1** is created (status: firing). `group_wait` (30s) starts. | *No notification yet (buffering).* |
| **15s** | **Alert B** `{instance="web02"}` arrives. | It matches Group 1 labels. Added to the bucket. | *No notification yet (buffering).* |
| **30s** | `group_wait` ends. | Flush the buffer. | **EMAIL 1**: Firing: web01, web02. |
| **2m** | Scrapes continue... | No labels changed. Prometheus sends exact same data. | *Silent (inside group_interval).* |
| **5m** | `group_interval` tick. | Check for changes. All alerts are identical to Email 1. | *Silent (No change).* |
| **6m** | **Alert B** resolves. | Alert B disappears or Prometheus sends `status: resolved`. | *Silent (Waiting for next tick).* |
| **10m** | `group_interval` tick. | **Change detected!** Alert B is gone. | **EMAIL 2**: Update: web02 RESOLVED, web01 FIRING. |
| **4h 10m** | Nothing changed. | `repeat_interval` (4h) has passed since Email 2. | **EMAIL 3**: Reminder: web01 is still FIRING. |
| **4h 12m** | **Alert A** resolves. | Group 1 is now empty. | *Silent (Waiting for next tick).* |
| **4h 15m**| `group_interval` tick. | **Change detected!** Group is empty. | **EMAIL 4**: Resolved: Group 1 (web01) completed. |

---

---

## 6. Resolving Alerts
An alert is considered **Resolved** when Prometheus stops sending it. 

1. **Prometheus side**: When the PromQL expression returns no results for a specific label set, Prometheus marks it as resolved.
2. **Payload**: Prometheus sends one final POST to Alertmanager with `status: "resolved"` and an `EndsAt` timestamp.
3. **Notification**: Alertmanager waits for the next `group_interval` tick to send the "Resolved" notification to your receiver (if `send_resolved: true` is set in the receiver config).

---

## 8. Nested Routes & Label Logic (The DB Example)

### 1. The Configuration Example
Below is the routing hierarchy we are analyzing. This demonstrates inheritance, overrides, and regex matching.

```yaml
# Root route.
route:
  group_by: ['alertname', 'cluster', 'service']
  group_wait: 30s
  group_interval: 5m
  repeat_interval: 3h
  receiver: team-X-mails # Default fallback

  # Child routes.
  routes:
  # Route Group A: Team Y services
  - match_re:
      service: ^(foo1|foo2|baz)$
    receiver: team-Y-mails
    routes:
    - match:
        severity: critical
      receiver: team-Y-pager

  # Route Group B: Database services
  - match:
      service: database
    receiver: team-DB-pager
    # OVERRIDE: Also group alerts by affected database name.
    group_by: [alertname, cluster, database]
    routes:
    - match:
        owner: team-X
      receiver: team-X-pager
    - match:
        owner: team-Y
      receiver: team-Y-pager
```

### 2. Where do `owner` and `team-X` come from?
In Alertmanager, labels like `owner`, `team`, or `service` are **NOT** defined in Alertmanager itself. They come from the **Alert Payload** sent by Prometheus.

*   **Prometheus Rule**: You define the label in your alerting rule:
    ```yaml
    alert: HighLatency
    expr: rate(...) > 0.5
    labels:
      owner: team-X   # <--- This is where it's defined!
      service: database
    ```
*   **Routing**: Alertmanager simply looks at the incoming labels and matches them against the `matchers` in the config.

### 3. Modern "Matchers" Syntax (v0.22+)
You asked if you can write them like PromQL. **Yes!** The modern `matchers` syntax is designed to look exactly like PromQL selectors.

*   **Old Way**:
    ```yaml
    match_re:
      service: ^(foo1|foo2|baz)$
    ```
*   **Modern Way (Recommended)**:
    ```yaml
    matchers:
      - service =~ "foo1|foo2|baz"
      - database =~ ".*[sS]ales.*"
    ```
    *Note: In YAML, `~` is a special character, so always wrap the matcher string in quotes.*

### 4. Multi-Level `group_by` (Overriding vs. Adding)
In the database example, when an alert enters the `service: database` route, it finds a **new** `group_by`.

*   **Override Logic**: The child `group_by` **completely replaces** the parent's `group_by`. It does **not** add to it.
*   **Result**: 
    - **Root Grouping**: `[alertname, cluster, service]`
    - **Database Grouping**: `[alertname, cluster, database]`
*   **Example Alert**: `{alertname="SlowQuery", cluster="Prod", service="database", database="InventoryDB"}`
    - Root would group by `[SlowQuery, Prod, database]`.
    - **BUT**, because it matched the `service: database` route, Alertmanager switches to grouping by `[SlowQuery, Prod, InventoryDB]`. If another alert comes from `database="LogsDB"`, it will go into a **different group** entirely, even though they are both the same service.

---

## 9. Inhibition Rules (Dependency Modeling)

### 1. What are they?
Inhibition rules allow you to suppress (mute) certain alerts if another alert is already firing. 
- **The Classic Example**: If the "Data Center" is down, don't notify me about "Server A", "Server B", and "Server C" being down. We already know why they are down!

### 2. Where are they defined?
Inhibition rules are **NOT** part of the `route` block. They are a **top-level** configuration item in `alertmanager.yml`, just like `route` or `receivers`. 

### 3. Updated Example with Inhibition
Here is our previous example, but now with a top-level `inhibit_rules` block added.

```yaml
# 1. Global/Common settings
global:
  resolve_timeout: 5m

# 2. INHIBITION RULES (Defined outside of routes!)
inhibit_rules:
  - source_matchers: [ severity="critical", alertname="NodeDown" ]
    target_matchers: [ severity="warning" ]
    # The condition: Both (source_matchers and target_matchers) must be in the datacenter && cluster labels && with the same values e.g. [datacenter="EU", cluster ="Prod"]
    equal: [ "datacenter", "cluster" ]

# 3. ROUTE HIERARCHY
route:
  group_by: ['alertname', 'cluster', 'service']
  receiver: team-X-mails
  routes:
    - match: { service: database }
      receiver: team-DB-pager
```

### 4. How it works (The Logic)
1.  **Source**: The "Master" alert that triggers the mute (e.g., `NodeDown`).
2.  **Target**: The "Victim" alerts that will be silenced (e.g., any `warning`).
3.  **Equal**: A list of labels that **must match** on both the source and target for the rule to apply. 

#### Example Logic Test:
Imagine your rule has `equal: ["datacenter", "cluster"]`:

*   **Alert A (Source)**: `{alertname="NodeDown", severity="critical", cluster="Prod", datacenter="EU"}` is FIRING.
*   **Alert B (Target candidate)**: `{alertname="SlowDB", severity="warning", cluster="Prod", datacenter="EU"}` 
    *   **Result**: **MUTED**. Both `cluster` ("Prod") and `datacenter` ("EU") match exactly.
*   **Alert C (Target candidate)**: `{alertname="SlowDB", severity="warning", cluster="Prod", datacenter="US"}` 
    *   **Result**: **NOT MUTED**. Even though the `cluster` matches, the `datacenter` is different ("US" != "EU"). Since we used `equal: ["datacenter", "cluster"]`, **ALL** labels in that list must match for the mute to happen.

### 5. PCA Exam Key Points
- Inhibit rules prevent **Alert Fatigue** by hiding redundant alerts.
- They match labels between a **Firing** alert (source) and a **Pending** alert (target).
- They live at the **root level** of the YAML, not inside routes.

---

