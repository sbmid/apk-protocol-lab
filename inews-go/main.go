/**
 * iNews Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [channel]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"inews-go/inews"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	channel := ""
	if len(os.Args) > 1 {
		channel = os.Args[1]
	}

	feed, err := inews.RSS(channel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> RSS] error: %v\n", err)
		os.Exit(1)
	}
	sample := feed.Items
	if len(sample) > 3 {
		sample = sample[:3]
	}
	printJSON("RSS FEED", map[string]any{
		"channel": feed.Channel,
		"count":   feed.Count,
		"sample":  sample,
	})

	sm, err := inews.Sitemap("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Sitemap] error: %v\n", err)
	} else {
		urls := sm.URLs
		if len(urls) > 3 {
			urls = urls[:3]
		}
		printJSON("SITEMAP", map[string]any{"count": sm.Count, "sample": urls})
	}

	live, err := inews.Streaming("inews")
	if err == nil {
		printJSON("LIVE STREAMING (iNews)", live)
	}
}
