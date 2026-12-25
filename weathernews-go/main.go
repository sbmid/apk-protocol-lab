/**
 * Weathernews Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run .
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"weathernews-go/weathernews"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	topics, err := weathernews.NewsTopics()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> NewsTopics] error: %v\n", err)
		os.Exit(1)
	}
	list, _ := topics["topics"].([]any)
	sample := list
	if len(sample) > 3 {
		sample = sample[:3]
	}
	printJSON("NEWS TOPICS", map[string]any{
		"count":  len(list),
		"sample": sample,
	})

	kanto, _ := weathernews.RegionalVideoURL("kanto")
	printJSON("REGIONAL VIDEO URL", map[string]string{"kanto": kanto})
}
