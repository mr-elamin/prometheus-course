# Lab 7.1: Node Exporter Setup & Troubleshooting

The course command is failing because of how your Linux system handles the root filesystem (`/`) and mount propagation.

---

## 1. Why isn't the port (`-p 9100:9100`) specified?

In the command:
```bash
docker run -d --net host ...
```
The flag **`--net host`** tells Docker **not** to isolate the container's network.
- **Normal Mode:** Container has its own IP and needs `-p` to "poke a hole" through to the host.
- **Host Mode:** The container uses the **host's physical network interface** directly.
- **Result:** Whatever port the application inside (Node Exporter) listens on (9100) is **automatically open** on your machine's IP. You don't need `-p`.

---

## 2. Fixing the `rslave` Error

**The Error:** `path / is ... not a shared or slave mount`
This happens because your host's root filesystem (`/`) is not set to "shared" mode, which Docker requires for the `rslave` propagation.

### The Fix:
You can simplify the volume mapping. Unless you are doing advanced mount tracking, you can usually drop the `rslave` for a lab environment, or ensure the mount is shared.

**Try this modified command:**
```bash
docker run -d --name node-exporter \
  --net host \
  --pid host \
  -v "/:/host:ro" \
  docker.io/prom/node-exporter:v1.9.1 \
  --path.rootfs=/host
```

*(Changes: removed `,rslave` which was causing the mount error on your specific OS configuration)*.

---

## 3. What do the flags do?

| Flag | Meaning |
| :--- | :--- |
| **`--net host`** | Use host's network (no need for `-p 9100:9100`). |
| **`--pid host`** | Let container see host processes (needed for process metrics). |
| **`-v /:/host:ro`** | Mount your real PC's hard drive into the container so it can measure disk space. |
| **`--path.rootfs=/host`** | Tells Node Exporter: "Don't look at the container's small disk, look at `/host` to see the real machine stats." |

---

## 4. Verification

Once the container is running:
1. Run `docker ps` to make sure it is `Up`.
2. Check your metrics:
   ```bash
   curl http://localhost:9100/metrics
   ```
3. Look for metrics starting with `node_` (e.g., `node_cpu_seconds_total`).
