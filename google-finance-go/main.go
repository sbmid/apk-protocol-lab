/**
 * Google Finance Go Client CLI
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

	"google-finance-go/gfinance"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	query := "AAPL stock"
	if len(os.Args) > 1 && os.Args[1] != "" {
		query = os.Args[1]
	}

	printJSON("QUOTE URL", map[string]string{
		"BBCA:IDX":    gfinance.QuoteURL("BBCA", "IDX"),
		"AAPL:NASDAQ": gfinance.QuoteURL("AAPL", "NASDAQ"),
	})

	sug, err := gfinance.SearchSuggestions(query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> SearchSuggestions] error: %v\n", err)
	} else {
		printJSON("SEARCH SUGGESTIONS", sug)
	}

	news, err := gfinance.News(query, 3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> News] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("NEWS SEARCH", news)
}
