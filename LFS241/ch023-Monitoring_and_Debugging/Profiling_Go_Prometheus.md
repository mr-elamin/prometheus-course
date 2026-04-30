# Deep Dive: Profiling Go Programs with `pprof`

You noticed the `/debug/pprof` page on port 9090. This is a built-in Go feature that allows you to "X-ray" a running program to see exactly what its CPU and Memory are doing.

## 1. What are these files?
When you click those links or use `curl`, you get **Protocol Buffer (binary)** files. These are not meant to be read by humans; they are meant to be read by `go tool pprof`.

### The Main Profile Types:
1.  **Heap (`/heap`)**: Shows memory allocation. Use this to find **Memory Leaks**.
2.  **Profile (`/profile`)**: Captures 30 seconds of CPU activity. Use this to find **Slow Functions**.
3.  **Goroutine (`/goroutine`)**: Shows what every "thread" is doing. Use this to find **Deadlocks**.

## 2. Using `go tool pprof` (Practical Lab)

Since Go is installed on your machine, you can run these commands directly.

### Step A: Collect the Data
Use `curl` to download a 30-second CPU profile from your running Prometheus:
```bash
# This will take 30 seconds to complete
curl -o cpu.pb.gz http://localhost:9090/debug/pprof/profile?seconds=30
```

### Step B: Analyze the Data
Now, open that file with the Go tool:
```bash
go tool pprof cpu.pb.gz
```

### Step C: The Interactive Commands
Once inside the `(pprof)` shell, use these:
*   `top10`: Shows the 10 functions using the most CPU.
*   `list <FunctionName>`: Shows the source code of a function and how much time each line takes!
*   `svg`: Generates a visual "Call Graph" image (requires `graphviz` installed).
*   `web`: Opens a beautiful interactive interface in your browser.

## 3. How to add this to YOUR Go programs
To get this same debug page in your own applications, you only need to import the `net/http/pprof` package. It registers itself automatically.

```go
package main

import (
    "net/http"
    _ "net/http/pprof" // Standard magic import
    "log"
)

func main() {
    // Your application logic here...

    // Start a separate debug server on a different port
    // Or just use your main server's mux
    log.Println("Debug server at :6060")
    log.Fatal(http.ListenAndServe("localhost:6060", nil))
}
```

## 4. Reading the "Heap" Text Format
In your request, you showed a text snippet from `debug=1`. 
*   `0: 0 [2: 1024]` means: "Currently 0 bytes in use, but 2 objects totaling 1024 bytes were allocated here since startup."
*   The hex codes (e.g., `0x2de8c70`) are memory addresses where the Go runtime tracks the function calls (the "Stack Trace").

---
**SRE Summary**: 
Use **Metrics** to know *when* something is wrong.
Use **Logs** to see *what* error is happening.
Use **pprof** to see *why* the code is slow or leaking memory.