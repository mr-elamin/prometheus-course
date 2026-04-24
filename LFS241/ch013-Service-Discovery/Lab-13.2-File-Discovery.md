# Lab 13.2: Configuring File-Based Service Discovery

`file_sd` is the "Swiss Army Knife" of service discovery. If Prometheus doesn't support your platform natively, you write your own script to output a JSON/YAML file, and Prometheus watches it.

## Step 1: Create the Target File
Create a file named `targets.yml` in the same directory as `prometheus.yml`.

**File**: `targets.yml`
```yaml
- targets:
    - 'd1:8080'
    - 'd2:8080'
  labels:
    env: production

- targets:
    - 'd3:8080'
  labels:
    env: staging
```

## Step 2: Configure Prometheus for File SD
Add this to `prometheus.yml`:

```yaml
- job_name: 'file-sd-demo'
  file_sd_configs:
    - files:
        - 'targets.yml'
      refresh_interval: 5m # Optional: How often to re-read (default is 5m, but watches are instant)
```

## Step 3: The "Magic" of File SD
1. **Dynamic Updates**: Change `env: production` to `env: testing` in `targets.yml` and save.
2. **Observe**: Prometheus picks up the change **immediately** without a restart or reload. It uses "Inotify" to watch the file system.

## Step 4: Exam Best Practice (Atomic Writes)
**Crucial for the Exam**: When a script updates `targets.yml`, it might be halfway through writing when Prometheus reads it. This causes errors.
*   **Solution**: Always use **Atomic Writes**.
*   **How**: Create a temporary file (`targets.yml.tmp`), then **rename** it to the final filename (`mv targets.yml.tmp targets.yml`). Renaming a file on Linux is an atomic operation.

---

## 5. Summary: Comparison for Exam
| Feature | Consul SD | File SD |
| :--- | :--- | :--- |
| **Connectivity** | Network-based (HTTP API) | Local File-based |
| **Speed** | Determined by `scrape_interval` | Instant (Inotify) |
| **Complexity** | High (Requires Consul cluster) | Low (Requires a simple script) |
| **Customization**| Defined by Consul tags | Unlimited (You write the file) |
