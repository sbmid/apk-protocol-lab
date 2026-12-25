/**
 * Pintarnya Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [query]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"pintarnya-go/pintarnya"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	query := "kurir"
	if len(os.Args) > 1 && os.Args[1] != "" {
		query = os.Args[1]
	}

	jobs, err := pintarnya.SearchJobs(query, 1, 3, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> SearchJobs] error: %v\n", err)
		os.Exit(1)
	}
	list, _ := jobs["list"].([]any)
	var sample []map[string]any
	for _, it := range list {
		if m, ok := it.(map[string]any); ok {
			emp, _ := m["employer"].(map[string]any)
			city, _ := m["city"].(map[string]any)
			sample = append(sample, map[string]any{
				"id":       m["id"],
				"title":    m["title"],
				"employer": emp["name"],
				"city":     city["name"],
			})
		}
	}
	printJSON("SEARCH JOBS: "+query, map[string]any{
		"pagination": jobs["pagination"],
		"sample":     sample,
	})

	cats, err := pintarnya.Categories()
	if err == nil {
		clist, _ := cats["list"].([]any)
		printJSON("CATEGORIES", map[string]any{"total": len(clist)})
	}
}
