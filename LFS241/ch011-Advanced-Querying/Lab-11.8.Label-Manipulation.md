# Lab 11.8: Label Manipulation (Bonus Study Guide)

**Note**: This topic is **NOT** explicitly covered in your current course labs, but it is a **CRITICAL** part of the PCA (Prometheus Certified Associate) exam. You will almost certainly face at least one question on `label_replace`.

---

## 1. Why do we need Label Manipulation?
Sometimes you need to join two metrics together (using `on`), but the labels don't match exactly.
*   Metric A has `instance="10.0.0.1:9100"`
*   Metric B has `host="10.0.0.1"`
*   **Problem**: You can't join them because the labels have different names and slightly different values (the port).

---

## 2. `label_replace()` - The Regex Powerhouse
This function allows you to create a **new** label based on an **existing** one using Regular Expressions.

### The Syntax:
`label_replace(vector, "new_label", "replacement_value", "source_label", "regex")`

### Real-World Example:
Strip the port from the `instance` label and put it in a new label called `host`.
```promql
label_replace(
  up, 
  "host",        # The name of the new label
  "$1",          # Use the first capture group from the regex
  "instance",    # The source label to look at
  "(.*):.*"      # Regex: "Everything before the last colon"
)
```
**Result**: `{instance="10.0.0.1:9100"}` becomes `{instance="10.0.0.1:9100", host="10.0.0.1"}`.

---

## 3. `label_join()` - The String Concatenator
This is much simpler. It joins the values of multiple labels together into a new one.

### The Syntax:
`label_join(vector, "new_label", "separator", "source_label_1", "source_label_2", ...)`

### Real-World Example:
Create a "unique_id" by joining the `job` and `instance` labels with a hyphen.
```promql
label_join(up, "unique_id", "-", "job", "instance")
```
**Result**: `{job="node", instance="srv1"}` becomes `{..., unique_id="node-srv1"}`.

---

## 4. Key Exam Concepts (The "Gotchas")

| Concept | `label_replace` | `label_join` |
| :--- | :--- | :--- |
| **Common Use** | Cleaning up data (removing ports, prefixes). | Creating aggregate IDs for joins. |
| **Regex Required?** | **Yes** (Standard RE2 syntax). | **No** (Just list labels). |
| **Missing Labels** | If source label is missing, the series is returned **unchanged**. | If any source label is missing, the series is returned **unchanged**. |
| **Overwriting** | If "new_label" already exists, it is **overwritten**. | If "new_label" already exists, it is **overwritten**. |

---

## 5. Summary Table for the Exam

| Goal | Function to Use |
| :--- | :--- |
| **Extract part of a label** | `label_replace` |
| **Rename a label** | `label_replace` (keep regex as `(.*)` and replacement as `$1`) |
| **Combine two labels** | `label_join` |
| **Fix "instance" mismatch** | `label_replace` |

### Practice Question Idea:
*"How would you create a label called `service_name` from a label called `container_name` if you only want the part before the first underscore?"*

**Answer**: 
`label_replace(metric, "service_name", "$1", "container_name", "([^_]*)_.*")`
