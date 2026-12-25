/**
 * ImageTools.org Go Client CLI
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

	"imagetools-go/imagetools"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	thumbs, err := imagetools.YouTubeThumbnail("https://www.youtube.com/watch?v=dQw4w9WgXcQ")
	if err == nil {
		printJSON("YOUTUBE THUMBNAILS", thumbs)
	}

	target := "https://en.wikipedia.org/wiki/Cat"
	if len(os.Args) > 1 && os.Args[1] != "" {
		target = os.Args[1]
	}
	res, err := imagetools.ExtractImages(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> ExtractImages] error: %v\n", err)
		os.Exit(1)
	}
	sample := res.Images
	if len(sample) > 3 {
		sample = sample[:3]
	}
	printJSON("EXTRACT IMAGES", map[string]any{
		"url":    res.URL,
		"title":  res.Title,
		"total":  res.Total,
		"sample": sample,
	})
}
