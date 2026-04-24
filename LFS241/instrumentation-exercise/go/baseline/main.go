package baseline

import (
	"flag"
	"log"
	"math/rand"
	"net/http"
	"time"
)

// demoAPI is our central "toolbox" for handling web requests.
type demoAPI struct{}

// register attaches our specific "tools" (handlers) to the web server's router.
func (a demoAPI) register(mux *http.ServeMux) {
	mux.HandleFunc("/api/foo", a.foo)
	mux.HandleFunc("/api/bar", a.bar)
}

// foo simulates an API endpoint that takes about 75-125ms to respond.
func (a demoAPI) foo(w http.ResponseWriter, r *http.Request) {
	log.Println("Handling foo...")

	// Simulate work: Sleep for [75ms + random(0-50ms)]
	time.Sleep(75*time.Millisecond + time.Duration(rand.Float64())*50*time.Millisecond)

	w.Write([]byte("Handled foo"))
}

// bar simulates an API endpoint that is slower, taking 150-250ms.
func (a demoAPI) bar(w http.ResponseWriter, r *http.Request) {
	log.Println("Handling bar...")
	// Simulate work: Sleep for [150ms + random(0-100ms)]
	time.Sleep(150*time.Millisecond + time.Duration(rand.Float64())*100*time.Millisecond)

	w.Write([]byte("Handled bar"))
}

// backgroundTask runs forever in its own "thread" (goroutine).
// It simulates a batch job that runs every 5 seconds and fails 30% of the time.
func backgroundTask() {
	log.Println("Starting background task loop...")
	bgTicker := time.NewTicker(5 * time.Second) // Trigger every 5s
	for {
		log.Println("Performing background task...")
		
		// Simulate the time the job takes to run (1.0 to 1.5 seconds)
		time.Sleep(1*time.Second + time.Duration(rand.Float64())*500*time.Millisecond)

		// 70% chance of success (rand > 0.3)
		if rand.Float64() > 0.3 {
			log.Println("Background task completed successfully.")
		} else {
			log.Println("Background task failed.")
		}

		<-bgTicker.C // Wait for the next 5-second tick
	}
}

func main() {
	// flag allows us to change the port via CLI: --web.listen-addr=:8080
	listenAddr := flag.String("web.listen-addr", ":12345", "The address to listen on for web requests.")

	// Start the background loop in a concurrent "goroutine"
	// Without 'go', the program would get stuck in the loop and never start the web server!
	go backgroundTask()

	api := &demoAPI{}
	api.register(http.DefaultServeMux) // Use the standard built-in router

	// Start the web server. This is a "blocking" call (it runs forever).
	log.Fatal(http.ListenAndServe(*listenAddr, nil))
}
