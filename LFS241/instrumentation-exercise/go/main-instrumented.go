package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// demoAPI now has a "Histogram" tool inside its toolbox for measuring latency.
type demoAPI struct {
	requestDurations *prometheus.HistogramVec
}

// newDemoAPI is our "Constructor". It creates the Histogram, registers it with Prometheus,
// and returns the demoAPI toolbox.
func newDemoAPI(reg prometheus.Registerer) *demoAPI {
	requestDurations := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "some_api_http_request_duration_seconds",
		Help: "A histogram of the demo API request durations in seconds.",
		// LinearBuckets: From 0.05s, step 0.025s, do 10 buckets
		Buckets: prometheus.LinearBuckets(.05, .025, 10),

		// you tell Prometheus: "I am going to use a label called handler."
	}, []string{"handler"}) // "handler" is our LABEL for distinguishing /foo from /bar

	// Register with Prometheus's central brain
	reg.MustRegister(requestDurations) // Here, *Bike isn't "doing" anything. It's just a LABEL.

	return &demoAPI{
		requestDurations: requestDurations,
	}
}

// register attaches handlers to the router but WRAPS them in an instrumentation function.
// register is a function sandwich: It takes the original handler (the "meat") and wraps it in a new function (the "bread")
// that adds extra functionality (recording latency) before and after calling the original handler.
func (a demoAPI) register(mux *http.ServeMux) {
	// 'instr' is a wrapper (MiddleWare)(the "bread"). It records the time before and after!
	// instr stands for "instrumentation" - it's a common term for this kind of wrapper that adds monitoring.
	instr := func(handler string, fn http.HandlerFunc) http.HandlerFunc { // This is the "bread" function that wraps the "meat" (the actual handler), it takes the (original handler/the actual function) (fn http.HandlerFunc) as an argument.
	  // The instrumentation (instr) function (the "bread") takes http.HandlerFunc and retrun also http.HandlerFunc, but it adds the latency recording logic around the original handler function (the "meat").
		return func(w http.ResponseWriter, r *http.Request) {
			// The "bread" starts recording time BEFORE calling the "meat" (the actual handler function).
			start := time.Now()
			fn(w, r) // Call the ACTUAL function (/foo or /bar) (the "meat")
			// calling this function will take some time
			// After the function finishes, we measure how long it took and record it in the Histogram.

			// Measure how long it took and record it in the Histogram
			// In your register function, you decide what the value for that label will be when you wrap the functions:
			// This is the most important part. Inside your instr closure, you take that string (e.g., "foo") and tell Prometheus to record the duration under that specific label value:
			a.requestDurations.WithLabelValues(handler).Observe(float64(time.Since(start)))
			// When you hit /api/foo, handler is "foo". Prometheus creates:
			// some_api_http_request_duration_seconds_count{handler="foo"} 1
			// When you hit /api/bar, handler is "bar". Prometheus creates:
			// some_api_http_request_duration_seconds_count{handler="bar"} 1
		}
	}

	// Wrap /api/foo and /api/bar so their latency is tracked.
	// mux.HandleFunc(<route>, insert(<prometheus label value `the key is <handler> defined above`>, <original handler function>))
	mux.HandleFunc("/api/foo", instr("foo", a.foo)) // we call the wrapper function 'instr' (the "bread") and pass in the original handler 'a.foo' (the "meat")
																									// instead of calling 'a.foo' directly, we call 'instr("foo", a.foo)' which returns a new function that wraps 'a.foo' with the latency recording logic.
	mux.HandleFunc("/api/bar", instr("bar", a.bar))
	// instr returns http.HandlerFunc that wraps the original handler (a.foo or a.bar which they are also http.HandlerFunc) and adds the latency recording logic around it.
}

func (a demoAPI) foo(w http.ResponseWriter, r *http.Request) {
	log.Println("Handling foo...")

	// in this function run the actual logic (the meat) of the /foo endpoint
	// To simulate the actual work of the /foo endpoint, we sleep for a random duration between 75ms and 125ms.

	// CRITICAL FIX: rand.Float64() returns a float (e.g. 0.5).
	// If you convert it to time.Duration IMMEDIATELY, it becomes 0 because Duration is an INT.
	// You MUST multiply the float by the milliseconds FIRST, then convert to Duration.

	// WRONG: time.Duration(0.5) * 50ms  => 0 * 50ms = 0
	// RIGHT: time.Duration(0.5 * float64(50*time.Millisecond))
	jitter := time.Duration(rand.Float64() * float64(50*time.Millisecond)) // retrun a random duration between 0 and 50ms
	time.Sleep(75*time.Millisecond + jitter)                               // Sleep for 75ms + [0 to 50ms]

	w.Write([]byte("Handled foo"))
}

func (a demoAPI) bar(w http.ResponseWriter, r *http.Request) {
	log.Println("Handling bar...")

	// The actual logic of the /bar endpoint is simulated by sleeping for a random duration between 150ms and 250ms.

	// BREAKDOWN: 150ms Minimum + (0 to 1.0) * 100ms
	// Fixed math: Multiply float by float, then cast to Duration.
	// jitter means "random variation" - it's a common term for adding some randomness to avoid "thundering herd" problems where many requests all happen at the same time.
	jitter := time.Duration(rand.Float64() * float64(100*time.Millisecond)) // This gives us a random duration between 0 and 100ms.
	time.Sleep(150*time.Millisecond + jitter)                               // Sleep for 150ms + [0 to 100ms]

	w.Write([]byte("Handled bar"))
}

// backgroundTask now accepts a 'Registerer' to create its own local metrics.
func backgroundTask(reg prometheus.Registerer) {
	// Counter (Only goes UP) - Total number of runs
	totalCount := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "background_task_runs_total",
		Help: "The total number of background task runs.",
	})
	// Counter - Failures only
	failureCount := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "background_task_failures_total",
		Help: "The total number of background task failures.",
	})
	// Gauge (Can go UP or DOWN) - Store the last timestamp
	lastSuccess := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "background_task_last_success_timestamp_seconds",
		Help: "The Unix timestamp in seconds of the last successful background task run.",
	})

	reg.MustRegister(totalCount)
	reg.MustRegister(failureCount)
	reg.MustRegister(lastSuccess)

	log.Println("Starting background task loop...")
	bgTicker := time.NewTicker(5 * time.Second)
	for {
		log.Println("Performing background task...")
		// Simulate a random duration that the background task needs to be completed.
		time.Sleep(1*time.Second + time.Duration(rand.Float64()*500)*time.Millisecond) // Simulate the time the job takes to run (1.0 to 1.5 seconds)

		// Simulate the background task either succeeding or failing (with a 30% probability).
		if rand.Float64() > 0.3 {
			log.Println("Background task completed successfully.")
			lastSuccess.Set(float64(time.Now().Unix())) // Record the NOW timestamp
		} else {
			failureCount.Inc() // Record a failure
			log.Println("Background task failed.")
		}
		totalCount.Inc() // Record a run attempt

		<-bgTicker.C
	}
}

func main() {
	listenAddr := flag.String("web.listen-addr", ":12345", "The address to listen on for web requests.")

	// YOU WERE MISSING THIS LINE:
	flag.Parse()

	fmt.Println("listenAddr Pointer:", listenAddr)
	fmt.Println("listenAddr Value:", *listenAddr)

	go backgroundTask(prometheus.DefaultRegisterer)

	api := newDemoAPI(prometheus.DefaultRegisterer)
	api.register(http.DefaultServeMux)

	http.Handle("/metrics", promhttp.Handler())

	log.Fatal(http.ListenAndServe(*listenAddr, nil))
}
