# cAdvisor: Missing Container Name Labels — Root Cause & Fix

## The Symptom

When querying Prometheus, container metrics were missing the `name` and `image` labels:

```promql
# Expected:
container_cpu_usage_seconds_total{name="grafana", image="grafana/grafana:11.6.0", ...}

# What we got:
container_cpu_usage_seconds_total{id="/system.slice/docker-8520323bec96...scope"}
```

cAdvisor was also crashing with this error repeated for every container:

```
Failed to create existing container: /system.slice/docker-<id>.scope:
failed to identify the read-write layer ID for container "<id>".
open /rootfs/var/lib/docker/image/overlayfs/layerdb/mounts/<id>/mount-id:
no such file or directory
```

---

## Root Cause

### What cAdvisor Was Trying to Do

cAdvisor needs to map a raw cgroup path like:
```
/system.slice/docker-8520323bec96c7fc6ebbb6cc6efa46f58f9f5f9d82b0dad4e37dedaab0bcce54.scope
```
...back to a human-readable Docker container name like `grafana`.

To do this, it reads a file on disk:
```
/var/lib/docker/image/overlayfs/layerdb/mounts/<container-id>/mount-id
```

That file tells cAdvisor which OverlayFS layer belongs to the container, and then it queries the Docker API to retrieve the container name and image.

### Why the File Didn't Exist

Running `docker info` revealed:
```
Storage Driver: overlayfs
  driver-type: io.containerd.snapshotter.v1
```

Docker was using the **containerd snapshotter** — a newer model introduced in Docker 25+ where Docker delegates all image layer storage to containerd instead of managing it itself.

In this model:
- Image layers are stored in `/var/lib/containerd/` (managed by containerd)
- The path `/var/lib/docker/image/overlayfs/layerdb/mounts/` is **never created**
- cAdvisor's Docker factory code was written before this model existed
- It assumes Docker always manages its own layers → file not found → labels are empty

---

## The Two Storage Driver Models

### Before — containerd snapshotter (`io.containerd.snapshotter.v1`)

```
┌──────────────┐        delegates storage        ┌─────────────────────┐
│    Docker    │  ─────────────────────────────▶  │    containerd       │
│  (thin API)  │                                  │  /var/lib/containerd│
└──────────────┘                                  └─────────────────────┘
                                                          ▲
                                               cAdvisor can't read here
```

- Docker becomes a thin wrapper over containerd
- `/var/lib/docker/image/` directories are not populated
- **cAdvisor breaks** — `mount-id` file missing

### After — Classic `overlay2`

```
┌──────────────┐    manages own layers    ┌───────────────────────────────────┐
│    Docker    │  ───────────────────────▶│  /var/lib/docker/image/overlay2/  │
│              │                          │  layerdb/mounts/<id>/mount-id ✅  │
└──────────────┘                          └───────────────────────────────────┘
                                                    ▲
                                          cAdvisor reads this → gets name/image
```

- Docker manages its own image layers in `/var/lib/docker/`
- `mount-id` files exist per container
- cAdvisor maps hex IDs → Docker API → `name="grafana"` ✅

---

## How OverlayFS Works

OverlayFS is the Linux kernel filesystem that makes container layers possible. Think of it as a stack of transparent sheets:

```
┌──────────────────────────────────────────┐
│  Read-Write Layer (upperdir)             │  ← container writes go here
├──────────────────────────────────────────┤
│  Image Layer 3 - app binaries (lowerdir) │  ← read-only
├──────────────────────────────────────────┤
│  Image Layer 2 - dependencies (lowerdir) │  ← read-only
├──────────────────────────────────────────┤
│  Image Layer 1 - base OS (lowerdir)      │  ← read-only (e.g. Alpine)
└──────────────────────────────────────────┘
           ▼ merged by kernel
  Container sees one unified filesystem
```

- **Image layers** are shared between containers using the same image (saves disk space)
- **Each container** gets its own private read-write layer on top
- When a container writes a file, it gets **copied up** to the writable layer (Copy-on-Write)
- When the container is deleted, only the writable layer is removed — the image layers remain

The `mount-id` file is simply a pointer that says: *"This container's writable layer is at overlay ID `abc123`"*.

---

## The Fix

Created `/etc/docker/daemon.json`:

```json
{
  "features": {
    "containerd-snapshotter": false
  }
}
```

Then restarted Docker:
```bash
sudo systemctl restart docker
```

Verified the change:
```bash
docker info | grep "Storage Driver"
# Storage Driver: overlay2   ✅
```

After restart:
- Docker recreated its own `layerdb/mounts/` structure
- `mount-id` files were created for every container
- cAdvisor successfully read them and queried the Docker API
- `name="grafana"`, `name="prometheus"`, `name="d1"` etc. all appeared ✅

---

## Trade-offs of the Fix

| | containerd snapshotter | overlay2 (classic) |
|---|---|---|
| cAdvisor compatibility | ❌ Broken | ✅ Works |
| Performance | Slightly faster (fewer layers) | Mature & stable |
| Kubernetes compatibility | Requires extra config | Standard |
| Docker version | Docker 25+ default | All versions |
| Layer storage location | `/var/lib/containerd/` | `/var/lib/docker/` |

For local labs and Prometheus monitoring, **overlay2 is the right choice**.

---

## Final Verification

```promql
container_cpu_system_seconds_total{name="grafana"}
```

Result:
```
container_cpu_system_seconds_total{
  name="grafana",
  image="grafana/grafana:11.6.0",
  id="/system.slice/docker-4713c2367bf5...scope",
  instance="cadvisor:8080",
  job="cadvisor"
} 0.823696
```
