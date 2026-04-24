package main

import (
	// "encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/shirou/gopsutil/v3/cpu"
)

// 1. Define the metric descriptor.
// To avoid collision with Node Exporter, I've prefixed it with "custom_".
// A Desc is the metadata: name, help string, and variable labels.
var cpuUsageDesc = prometheus.NewDesc(
	"custom_node_cpu_seconds_total",
	"Seconds the CPUs spent in each mode (Custom Exporter).",
	[]string{"cpu", "mode"}, // Label keys that will be provided during Collect
	nil, // what are const labels? they are labels that are the same for every metric. For example, 
			 // if you had a metric that was always for a specific host, you could add a const label like "host=webserver1". In this case, we don't have any const labels, so we pass nil.
)

// 2. Exporter is our custom struct. It "implements" the prometheus.Collector interface.
type Exporter struct{}

// 3. Describe is called once by Prometheus. It just says "hey, I will be sending these types of metrics."
func (e *Exporter) Describe(ch chan<- *prometheus.Desc) {
	ch <- cpuUsageDesc
}

// 4. Collect is the "Scrape" logic. It runs every time Prometheus visits /metrics.
func (e *Exporter) Collect(ch chan<- prometheus.Metric) {
	// We use gopsutil to fetch raw host CPU data.
	// percpu=true ensures we get a list for each core (cpu0, cpu1, etc.)
	times, err := cpu.Times(true)
	if err != nil {
		log.Printf("Error getting CPU times: %v", err)
		return
	}

	// MarshallIndent is the Go equivalent of JSON.stringify(json, null, 2)
	// prettyJSON, err := json.MarshalIndent(times, "", "  ")
	// if err != nil {
	// 	log.Printf("Error marshalling JSON: %v", err)
	// } else {
	// 	log.Printf("Fetched CPU times:\n%s", string(prettyJSON))
	// }
	log.Printf("Fetched CPU times: %+v", times)

	for i, t := range times {
		cpuLabel := fmt.Sprintf("cpu%d", i)

		// 5. Create "Constant Metrics" (Throw-away/Disposable).
		// We don't store the state. we just fetch, translate, and send.
		// Value types: User, System, Idle, Iowait.
		ch <- prometheus.MustNewConstMetric(cpuUsageDesc, prometheus.CounterValue, t.User, cpuLabel, "user")
		ch <- prometheus.MustNewConstMetric(cpuUsageDesc, prometheus.CounterValue, t.System, cpuLabel, "system")
		ch <- prometheus.MustNewConstMetric(cpuUsageDesc, prometheus.CounterValue, t.Idle, cpuLabel, "idle")
		ch <- prometheus.MustNewConstMetric(cpuUsageDesc, prometheus.CounterValue, t.Iowait, cpuLabel, "iowait")
		//                                  ^             ^                        ^         ^          ^
    //                                  Identity      it's a Counter           TheValue  Pos.0(cpu)  Pos.1(mode)
	}
}

func main() {
	// 6. Registration: Tell the Prometheus library to use our custom collector.
	exporter := &Exporter{}
	prometheus.MustRegister(exporter)

	// 7. HTTP Server: Serve the metrics on port 9101.
	fmt.Println("Starting Custom CPU Exporter on :9101...")
	http.Handle("/metrics", promhttp.Handler())
	log.Fatal(http.ListenAndServe(":9101", nil))
}
