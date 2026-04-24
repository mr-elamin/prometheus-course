package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Handle incoming alert webhooks
func handler(w http.ResponseWriter, r *http.Request) {
	// Read the JSON body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Cannot read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	
	fmt.Printf("Received raw JSON: %s\n", string(body))

	// Parse JSON into a generic map
	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		fmt.Printf("Error unmarshalling JSON: %v\n", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Extract standard Alertmanager fields
	status, _ := payload["status"].(string)
	alerts, ok := payload["alerts"].([]interface{})
	if !ok {
		alerts = []interface{}{}
	}

	// Replicate the formatting of the original Python script
	fmt.Printf("Received %d %s alerts:\n", len(alerts), status)

	printSection("\tGrouping labels:", payload["groupLabels"])
	printSection("\tCommon labels:", payload["commonLabels"])
	printSection("\tCommon annotations:", payload["commonAnnotations"])

	fmt.Println("\t\tAlert details:")
	for i, alertObj := range alerts {
		alert, ok := alertObj.(map[string]interface{})
		if !ok {
			continue
		}
		fmt.Printf("\t\t\tAlert %d:\n", i)
		
		labels := formatMap(alert["labels"])
		annotations := formatMap(alert["annotations"])

		fmt.Printf("\t\t\t\tLabels: %v\n", labels)
		fmt.Printf("\t\t\t\tAnnotations: %v\n", annotations)
	}

	w.WriteHeader(http.StatusOK)
}

func printSection(title string, data interface{}) {
	fmt.Println(title)
	m, ok := data.(map[string]interface{})
	if !ok {
		return
	}
	for k, v := range m {
		fmt.Printf("\t\t%s = '%v'\n", k, v)
	}
}

func formatMap(data interface{}) string {
	m, ok := data.(map[string]interface{})
	if !ok {
		return "{}"
	}
	// Basic map to string format
	str := "{"
	first := true
	for k, v := range m {
		if !first {
			str += ", "
		}
		str += fmt.Sprintf("'%s': '%v'", k, v)
		first = false
	}
	str += "}"
	return str
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Listening on port 9595...")
	if err := http.ListenAndServe(":9595", nil); err != nil {
		fmt.Printf("Server failed: %v", err)
	}
}
