# Lab 12.0: Relabeling Fundamentals (The "Post-Discovered" Controller)

Relabeling is one of the most powerful features in Prometheus. It allows you to transform, filter, and rename metadata **before** it becomes a metric in your database.

---

## 1. Where does Relabeling happen?
There are four specific stages where you can apply relabeling rules:

| Section | Purpose | When it happens |
| :--- | :--- | :--- |
| **`relabel_configs`** | **Target Filtering** | Before the scrape happens. (Decide *who* to talk to). |
| **`metric_relabel_configs`** | **Sample Filtering** | After the scrape, before storage. (Decide *what* to keep). |
| **`alert_relabel_configs`** | **Alert Routing** | Before sending to Alertmanager. (e.g., remove replica labels). |
| **`write_relabel_configs`** | **Remote Storage** | Before sending data to a remote long-term DB. |

---

## 2. Hidden Labels (`__` double underscore)
During the relabeling phase, Prometheus uses special "hidden" labels that are deleted once the process finishes.

*   **`__name__`**: The name of the metric (e.g., `up`, `node_cpu_seconds_total`). (the only hidden label that persist after scrapping)
*   **`__address__`**: The `<host>:<port>` of the target.
*   **`__metrics_path__`**: The URL path (default is `/metrics`).
*   **`__meta_...`**: Metadata provided by service discovery (e.g., Kubernetes pod names).

---

## 3. The Anatomy of a Relabeling Rule

Every relabeling rule follows a specific flow:
1. **Fetch** labels (`source_labels`)
2. **Combine** them (`separator`)
3. **Match** them (`regex`)
4. **Transform/Modify** (`action`, `target_label`, `replacement`)

---

## 4. Understanding Key Fields

### `source_labels` & `separator`
If you provide multiple `source_labels`, Prometheus joins their **values** together using the `separator` (default is `;`).
*   **Example**: `source_labels: [job, instance]` and `separator: ';'`.
*   If `job="node"` and `instance="srv1:9100"`, the resulting string is **`node;srv1:9100`**.
*   The `regex` then tries to match this combined string.

```yaml
- source_labels: [job, instance]
  separator: ';'          # Joins values as "node;srv1:9100"
  regex: 'node;.*'        # Matches because the string starts with "node;"
  action: keep            # Only keep if job is 'node'
```

### `regex` (The Matcher)
The regex matches against the **combined string of values** (e.g., `node;srv1:9100`), NOT the label names themselves.
*   **Search Scope**: If your regex is `.*srv1.*`, it will search the entire string `node;srv1:9100`. Since `srv1` is present, it's a "match."
*   **Action Trigger**: If the regex matches, the `action` is performed. If it doesn't match, Prometheus moves to the next rule in the list.

### `replacement` & Capture Groups (`$1`, `$2`)
Capture groups are defined by parentheses `()` in your `regex`. They allow you to "pluck" pieces of the source values to reuse them.

*   **$1**: The content of the 1st set of `()`.
*   **$2**: The content of the 2nd set of `()`, and so on.

#### Example: Extracting the Hostname
Goal: Take `srv1:9100` and create a new label `host` that contains only `srv1`.

```yaml
- source_labels: [instance]
  regex: '(.*):9100'      # Group 1 is (.*)
  target_label: 'host'    # The name of the new label
  replacement: '${1}'     # Use the content of Group 1
  action: replace
```
*   **Input**: `instance="srv1:9100"`
*   **Regex result**: Group 1 = `srv1`
*   **Target result**: New label `host="srv1"` is created.

#### Example: Swapping order with two groups
Goal: Take `node;srv1` and turn it into `srv1-node`.

```yaml
- source_labels: [job, instance]
  separator: ';'
  regex: '(.*);(.*)'      # Group 1 is job, Group 2 is instance
  target_label: 'display_name'
  replacement: '$2-$1'    # Swap them
  action: replace
```
*   **Input string**: `node;srv1`
*   **Result**: `display_name="srv1-node"`

---

## 5. Advanced Actions for the Exam

| Action | Meaning | Example Use Case |
| :--- | :--- | :--- |
| **`replace`** | **Copy-Paste.** Sets `target_label` to `replacement`. | Copying `__address__` to `instance`. |
| **`keep`** | **The Whitelist.** If it matches, keep it. Else, **DESTROY** it. | "Only keep targets with label team=dev." |
| **`drop`** | **The Blacklist.** If it matches, **DESTROY** it. Else, keep it. | "Remove targets labeled env=staging." |
| **`labelmap`** | Renames multiple labels at once using a regex. | Convert all `__meta_k8s_label_(.*)` into `k8s_$1`. |
| **`labeldrop`** | Deletes specific labels by name. | "Remove the 'password' label from metrics." |
| **`labelkeep`** | Deletes everything **except** these labels. | "Only allow 'job' and 'instance' labels to reach the DB." |
| **`hashmod`** | Spreads targets across multiple Prometheus servers. | **Horizontal Sharding**: Assigning 1/4 of targets to this server. |

---

## 7. Deep Dive: YAML Examples for Every Action

### 1. `replace` (The "Copy-Paste" tool)
**Key Concept**: `replace` acts like a copy-paste operation. It creates a **new** label or overwrites an **existing** one, but it **never** removes a target from discovery.

#### Example A: Simple Copy (No Regex)
If you don't use a `regex`, Prometheus assumes the regex is `(.*)` (match everything) and the replacement is `$1`. This is a pure copy-paste.

```yaml
# These two blocks are EXACTLY equivalent:

# Shorthand (Best practice for simple copies)
- source_labels: [__address__]
  target_label: 'instance'
  action: replace

# Longhand (What Prometheus does behind the scenes)
- source_labels: [__address__]
  target_label: 'instance'
  regex: '(.*)'
  replacement: '$1'
  action: replace
```

#### Example B: Extracting with Regex
**Scenario**: Extract just the hostname (before the colon) from `__address__`.
```yaml
- source_labels: [__address__]
  regex: '(.*):.*'        # Match everything before the colon
  target_label: 'node_name'
  replacement: '$1'       # Result: node_name="srv1" if __address__ was srv1:8080
  action: replace
```

#### Example C: Static Value Assignment (The "Stamp")
You can use `replace` to **force** a label and value onto every target, ignoring any input.

```yaml
- target_label: 'datacenter'
  replacement: 'us-east-1'
  action: replace
```
*   **How it works**: Since no `source_labels` are defined, Prometheus doesn't look at any existing data. It simply "stamps" every target with `datacenter="us-east-1"`.
*   **Result**: If the label `datacenter` didn't exist, it is **created**. If it did exist, its value is **overwritten**.
*   **Why use this?**: To add global context (like `region`, `env`, or `team`) that isn't provided by the cloud provider or service discovery.

**⚠️ Important**: Unlike `keep` or `drop`, the `replace` action **cannot fail the target**. If the regex doesn't match, Prometheus simply skips the rule and follows the next one. The target remains "Discovered."

### 2. `keep` / `drop` (The "Gatekeepers")
These are **not** identical; they are opposites.

#### Option 1: Using `keep` (The Whitelist - Safer)
This means: **"Throw away everything UNLESS it matches."**
```yaml
- source_labels: [env]
  regex: 'production'     # The "Allowed" value
  action: keep            # Keep matching targets, DESTROY everything else
```

#### Option 2: Using `drop` (The Blacklist)
This means: **"Keep everything UNLESS it matches."**
```yaml
- source_labels: [env]
  regex: 'staging|dev'    # The "Forbidden" values
  action: drop            # Destroy matching targets, KEEP everything else
```

### 3. `labelmap`
**Scenario**: Kubernetes discovery gives many labels like `__meta_kubernetes_pod_label_app`. You want to strip that long prefix and just have a label named `app`.

```yaml
- regex: '__meta_kubernetes_pod_label_(.*)' # Matches the label NAME (e.g., __meta_kubernetes_pod_label_app)
  replacement: '$1'                         # New name becomes 'app'
  action: labelmap                          # Apply to all matching label names
```
*   **Crucial Difference**: Unlike other actions, `labelmap` **does not use `source_labels`**. It scans **every** label name available and if the name matches the `regex`, it creates a new label with the name specified in `replacement`.
*   **Result**: `__meta_kubernetes_pod_label_app="nginx"` results in a new label `app="nginx"`.

### 4. `labeldrop` / `labelkeep`
**Scenario**: You want to remove sensitive biological or security labels (like `auth_token`) from your metrics before they are stored.

```yaml
# Delete specific labels
- regex: 'auth_token|secret_key'
  action: labeldrop

# Delete everything EXCEPT 'job' and 'instance'
- regex: 'job|instance'
  action: labelkeep
```

### 5. `hashmod` (Sharding)
**Scenario**: You have 4 Prometheus servers. You want this specific server to only handle 25% of the targets to balance the load.

```yaml
- source_labels: [__address__]
  modulus: 4              # Divide targets into 4 groups (0, 1, 2, 3)
  target_label: '__tmp_shard_id'
  action: hashmod

- source_labels: [__tmp_shard_id]
  regex: '0'              # Only keep the group where remainder is 0
  action: keep
```

---

## 8. Exam Readiness: Job Isolation & Scope

A common trick question on the exam involves the "Scope" of relabeling rules.

### 1. Job-Level Isolation
Rules defined under `scrape_configs` -> `job_name` are **isolated** to that specific job.
*   **Target Relabeling (`relabel_configs`)**: Only affects targets within that specific job.
*   **Metric Relabeling (`metric_relabel_configs`)**: Only affects metrics scraped from that specific job (including the `up` metric for that job).
*   **Example**: If you drop all metrics in `job: demo`, the metrics for `job: node` remain completely safe.

### 2. Evaluated Per-Target
Prometheus evaluates these rules on a **per-target basis**.
1. Target discovery occurs.
2. The rules for that target's **assigned job** are fetched.
3. Rules are applied in order (top-to-bottom) as a pipeline.

### 3. Global Rule Warning
*   There is **NO global** `metric_relabel_configs` block to apply to all jobs at once.
*   You must define rules inside each individual job.

### 4. Truly "Global" Scopes
Only these two stages exist outside of individual jobs:
*   **`alert_relabel_configs`**: Applies to **all** alerts before they leave the Prometheus server.
*   **`write_relabel_configs`**: Applies to **all** metrics before they are sent to a remote database.

---

## 9. Lab 12.1: Dropping Samples (Example)
If you want to save disk space by only keeping `demo_` and `http_` metrics:

```yaml
metric_relabel_configs:
  - source_labels: [__name__]
    regex: '(demo_|http_).*'
    action: keep
```

**⚠️ Critical**: If you apply this rule, you will lose the `up` metric for this specific job!
**⚠️ Exam Warning**: `metric_relabel_configs` happens **after** the scrape. This means you still pay the network cost of downloading the metrics, but you don't pay the disk cost of storing them.




