/**
 * SEOmator Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [url]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"seomator-go/seomator"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	target := "https://example.com"
	if len(os.Args) > 1 && os.Args[1] != "" {
		target = os.Args[1]
	}

	printJSON("SLUG GENERATOR", map[string]any{
		"input": "Cara Membuat Website!",
		"slug":  seomator.SlugGenerator("Cara Membuat Website!"),
	})

	meta, err := seomator.MetaTags(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> MetaTags] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("META TAGS: "+target, meta)
}
