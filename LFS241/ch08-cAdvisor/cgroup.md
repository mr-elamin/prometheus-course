# Control Groups (cgroups) — Complete Guide

## What Is a cgroup?

A **control group (cgroup)** is a Linux kernel feature that lets you organize processes into groups and then apply resource limits, accounting, and controls to those groups.

Think of it as the **"resource accountant + enforcer"** for processes:

| Role | What it does |
|---|---|
| **Accountant** | Tracks how much CPU, RAM, disk I/O a group of processes uses |
| **Enforcer** | Limits how much a group is *allowed* to use |
| **Isolator** | Prevents one group from impacting another |

This is the foundation of how **Docker, Kubernetes, and systemd** manage container and service resources.

---

## Why cgroups Matter to You as a Developer

Every time you run a Docker container, the kernel creates a cgroup for it:

```bash
# This container gets its own cgroup automatically:
docker run -d --name=grafana --memory=512m grafana/grafana:11.6.0

# Its cgroup path on your system:
/sys/fs/cgroup/system.slice/docker-8520323bec96...scope
```

Prometheus/cAdvisor reads these cgroup files directly — **not Docker's API** — to get CPU and memory metrics. That's why the cgroup filesystem is central to how container monitoring works.

---

## cgroup v1 vs cgroup v2

There are two versions of cgroups. Modern Linux systems (Ubuntu 22.04+, Debian 12+) use **v2 exclusively**.

### cgroup v1 (Legacy)

```
/sys/fs/cgroup/
├── memory/          ← memory controller
│   └── docker/
│       └── <id>/    ← one folder per container, per resource type
├── cpu/
│   └── docker/
│       └── <id>/
├── pids/
│   └── docker/
│       └── <id>/
└── ...
```

- **Each resource type** (cpu, memory, pids) had its own separate hierarchy
- A process could belong to **different groups** in different hierarchies
- This created inconsistency and complexity
- **A process could be in `/cpu/group-a` but `/memory/group-b`** — hard to reason about

### cgroup v2 (Modern — what your system uses)

```
/sys/fs/cgroup/
├── system.slice/
│   ├── docker.service/
│   ├── docker-8520...scope/    ← ONE folder per container, ALL resources
│   │   ├── cpu.max
│   │   ├── memory.max
│   │   ├── memory.current
│   │   ├── pids.max
│   │   └── ...
│   └── ...
└── ...
```

- **Single unified hierarchy** — one tree for all resources
- A process belongs to **exactly one cgroup**
- Much cleaner, consistent, and what all modern tools expect
- **Key change**: threads and processes are tracked differently

---

## The `/sys/fs/cgroup` Filesystem

This is a **pseudo-filesystem** (virtual filesystem) — the files you see here are not stored on disk. They are **windows into the kernel's internal state**. Reading them queries the kernel; writing to them sends instructions to the kernel.

```bash
ls /sys/fs/cgroup
```

### Root-Level Files (Control the Whole System)

| File | What it controls |
|---|---|
| `cgroup.controllers` | Lists all available controllers (cpu, memory, io, pids...) |
| `cgroup.subtree_control` | Which controllers are active for child groups |
| `cgroup.procs` | PIDs of processes in the root cgroup |
| `memory.stat` | System-wide memory statistics |
| `cpu.stat` | System-wide CPU statistics |
| `cgroup.stat` | Number of cgroups alive/dying in the system |

### What "Controllers" Are

A controller is a kernel subsystem that manages one type of resource:

| Controller | Resource it manages |
|---|---|
| `cpu` | CPU time allocation and throttling |
| `memory` | RAM and swap limits |
| `io` | Disk I/O bandwidth and throttling |
| `pids` | Maximum number of processes/threads |
| `cpuset` | Which CPU cores a cgroup can use |
| `hugetlb` | Huge memory pages |

---

## Navigating the cgroup Hierarchy

### Your Docker Containers in cgroups

```bash
# List all Docker container cgroups:
ls /sys/fs/cgroup/system.slice/ | grep docker

# Output (one entry per running container):
# docker-8520323bec96...scope
# docker-35ad7d04efd2...scope
# docker-4713c2367bf5...scope
```

```bash
# Read the CURRENT memory usage of the grafana container:
cat /sys/fs/cgroup/system.slice/docker-4713c2367bf5...scope/memory.current
# 87556096   ← bytes (83 MB)

# Read the memory LIMIT set on it:
cat /sys/fs/cgroup/system.slice/docker-4713c2367bf5...scope/memory.max
# max        ← no limit set

# Read CPU usage in microseconds:
cat /sys/fs/cgroup/system.slice/docker-4713c2367bf5...scope/cpu.stat
# usage_usec 823696
# user_usec 612440
# system_usec 211256
```

### Files Inside Every cgroup Subdirectory

When you create a subgroup (or Docker creates one), these files appear automatically:

| File | Purpose |
|---|---|
| `cgroup.procs` | Write a PID here to move a process into this cgroup |
| `memory.current` | Current memory usage in bytes |
| `memory.max` | Hard memory limit (write to enforce it) |
| `memory.high` | Soft memory limit (triggers throttling) |
| `memory.min` | Guaranteed minimum memory |
| `memory.peak` | Highest memory usage ever recorded |
| `cpu.max` | CPU bandwidth limit: `quota period` (e.g. `50000 100000` = 50% of 1 core) |
| `cpu.weight` | Relative CPU priority (default 100) |
| `pids.max` | Max number of processes (prevents fork bombs) |
| `pids.current` | Current number of processes in this cgroup |
| `cgroup.events` | Notifies when the last process exits |
| `cgroup.freeze` | Write `1` to freeze all processes in the group |
| `cgroup.kill` | Write `1` to kill all processes in the group |

---

## How to Use cgroups Manually

### Create a cgroup
```bash
# Just create a directory — the kernel does the rest:
sudo mkdir /sys/fs/cgroup/my-test-group

# It auto-populates with all the control files:
ls /sys/fs/cgroup/my-test-group
# cgroup.procs  memory.max  cpu.max  pids.max ...
```

### Move a Process Into It
```bash
# Move process with PID 12345 into the group:
echo 12345 | sudo tee /sys/fs/cgroup/my-test-group/cgroup.procs
```

### Apply a Memory Limit
```bash
# Limit to 100MB:
echo "104857600" | sudo tee /sys/fs/cgroup/my-test-group/memory.max

# Now any process in this group gets killed (OOM) if it exceeds 100MB
```

### Apply a CPU Limit
```bash
# Allow only 25% of one CPU core:
# Format: quota(us) period(us) — 25000/100000 = 25%
echo "25000 100000" | sudo tee /sys/fs/cgroup/my-test-group/cpu.max
```

### Delete a cgroup
```bash
# Must be empty (no processes) first:
sudo rmdir /sys/fs/cgroup/my-test-group
```

---

## How systemd Uses cgroups

On modern Linux, **systemd is the cgroup manager**. Every service and scope it creates gets its own cgroup:

```
/sys/fs/cgroup/
├── system.slice/             ← system services
│   ├── docker.service/       ← the Docker daemon itself
│   ├── sshd.service/
│   └── docker-<id>.scope/    ← each Docker container = one scope
├── user.slice/               ← user session processes
│   └── user-1000.slice/
│       └── session-1.scope/
└── init.scope/               ← PID 1 (systemd itself)
```

When you run `docker run`, Docker tells systemd to create a new **transient scope unit** for that container. systemd creates the cgroup directory under `system.slice/` and Docker puts the container's process in it.

This is why cAdvisor sees paths like `/system.slice/docker-<id>.scope` instead of the old `/docker/<id>`.

```bash
# See the full cgroup tree with resource usage:
systemd-cgtop

# See which cgroup a process is in:
cat /proc/<PID>/cgroup
```

---

## How cAdvisor Uses cgroups

cAdvisor watches `/sys/fs/cgroup` using **inotify** (Linux filesystem event notifications):

```
Kernel creates new cgroup dir  →  inotify event fires  →  cAdvisor detects new container
/sys/fs/cgroup/system.slice/docker-<id>.scope created

cAdvisor then:
1. Reads /sys/fs/cgroup/...scope/cpu.stat         → CPU metrics
2. Reads /sys/fs/cgroup/...scope/memory.current   → Memory metrics
3. Reads /var/lib/docker/image/overlay2/layerdb/mounts/<id>/mount-id
4. Queries Docker API with that ID → gets name="grafana" label
5. Exports as Prometheus metrics: container_cpu_usage_seconds_total{name="grafana"}
```

Step 3 and 4 are what broke when Docker used the containerd snapshotter — the `mount-id` file didn't exist.

---

## cgroup v2 Key Improvements Over v1

| Feature | v1 | v2 |
|---|---|---|
| Hierarchy | Multiple (one per controller) | Single unified tree |
| Process assignment | Could be split across controllers | One cgroup per process |
| Thread support | Processes only | Separate thread-level control |
| OOM kill behavior | Killed individual processes | Kills **entire cgroup as a unit** (since kernel 4.19) |
| Pressure stall info | Not available | `cpu.pressure`, `memory.pressure`, `io.pressure` |
| Delegation safety | Unsafe for unprivileged users | Safe unprivileged delegation |

### OOM Killer Awareness (Kernel 4.19+)

Before v2, when a container ran out of memory, the kernel would kill **one random process** inside it — often not the right one, leaving the container in a broken half-alive state.

With v2, you can set:
```bash
echo 1 > /sys/fs/cgroup/my-group/memory.oom.group
```

Now when any process in the group triggers OOM, the kernel kills **the entire cgroup at once** — the container dies cleanly instead of becoming a zombie.

---

## Pressure Stall Information (PSI)

cgroup v2 introduced **pressure files** — a way to measure how much time processes spent waiting for resources:

```bash
cat /sys/fs/cgroup/system.slice/docker-<id>.scope/memory.pressure
# some avg10=0.00 avg60=0.00 avg300=0.00 total=0
# full avg10=0.00 avg60=0.00 avg300=0.00 total=0
```

| Field | Meaning |
|---|---|
| `some` | % of time at least ONE process was stalled waiting |
| `full` | % of time ALL processes were stalled (nothing running) |
| `avg10` | Average over last 10 seconds |
| `avg60` | Average over last 60 seconds |
| `avg300` | Average over last 5 minutes |

This is extremely valuable for detecting **memory pressure before OOM** or **CPU starvation** — Prometheus can scrape these for early warning alerts.

---

## Practical Commands Reference

```bash
# Show the full cgroup tree with live resource usage (like top for cgroups):
systemd-cgtop

# See all cgroups for running Docker containers:
ls /sys/fs/cgroup/system.slice/ | grep docker-

# Get memory usage of a specific container (replace <id> with actual ID):
cat /sys/fs/cgroup/system.slice/docker-<id>.scope/memory.current

# Get CPU stats of a container:
cat /sys/fs/cgroup/system.slice/docker-<id>.scope/cpu.stat

# Find which cgroup a process belongs to:
cat /proc/$(pgrep grafana)/cgroup

# Show controllers available on the system:
cat /sys/fs/cgroup/cgroup.controllers

# Show controllers enabled for child groups:
cat /sys/fs/cgroup/cgroup.subtree_control
```

---

## Summary

```
Linux Kernel
    │
    ▼
cgroup v2 (/sys/fs/cgroup)  ← virtual filesystem, lives in RAM
    │
    ├── system.slice/           ← managed by systemd
    │   ├── docker.service/     ← Docker daemon
    │   ├── docker-abc...scope/ ← container 1 (grafana)
    │   │   ├── memory.current  ← 87MB
    │   │   ├── memory.max      ← unlimited
    │   │   └── cpu.stat        ← 823ms used
    │   └── docker-def...scope/ ← container 2 (prometheus)
    │
    └── user.slice/
        └── your terminal session

Docker → tells systemd → systemd creates cgroup scope → container runs inside it
cAdvisor → watches /sys/fs/cgroup → reads stats → exports to Prometheus
Prometheus → scrapes cAdvisor → stores time series
Grafana → queries Prometheus → displays dashboards
```
