# Lab 23.0: Monitoring and Debugging (pprof)

Profiling allows you to look inside a running Go application (like Prometheus) to see exactly how it is using CPU, Memory, and Goroutines.

---

## 1. Running pprof against Prometheus
By default, Prometheus exposes its pprof endpoints at `http://localhost:9090/debug/pprof/`.

### CPU (Processor) Profile
Analyzes where the CPU is spending most of its time over a 30-second window.
```bash
go tool pprof -http=:8081 http://localhost:9090/debug/pprof/profile
```

### RAM (Memory/Heap) Profile
Analyzes current memory consumption and which objects are currently held in the heap.
```bash
go tool pprof -http=:8082 http://localhost:9090/debug/pprof/heap
```

### RAM (All Allocations)
Analyzes every allocation since the application started, even if the memory has been garbage collected. Use this to find "Garbage Pressure."
```bash
go tool pprof -http=:8083 -alloc_space http://localhost:9090/debug/pprof/heap
```

### Goroutine Profile
Analyzes all current Goroutines and their stack traces. Use this to find "Goroutine Leaks" or deadlocks.
```bash
go tool pprof -http=:8084 http://localhost:9090/debug/pprof/goroutine
```

---

## 2. Key Terminology for Profiles
*   **Sample Value**: The metric being measured (seconds for CPU, bytes for RAM).
*   **Flat**: The time/memory spent in the function itself.
*   **Cum (Cumulative)**: The time/memory spent in the function AND all the functions it calls.
*   **Inuse_space**: Current memory held (useful for leaks).
*   **Alloc_space**: All memory ever allocated (useful for high GC pressure analysis).

---

## 3. Visualization Features
When using the `-http` flag, a web interface opens where you can view:
1.  **Graph**: A visual flow of function calls (larger boxes = higher resource usage).
2.  **Top**: A list of functions sorted by resource impact.
3.  **Flame Graph**: A stack-trace visualization (wider blocks = more resources).
4.  **Source**: Line-by-line resource usage mapped directly to the code.
