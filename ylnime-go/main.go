/**
 * YLnime Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [slug] [reso]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"ylnime-go/ylnime"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	slug := "hotaru-yomeiri-sub-indo"
	reso := "720p"
	if len(os.Args) > 1 && os.Args[1] != "" {
		slug = os.Args[1]
	}
	if len(os.Args) > 2 && os.Args[2] != "" {
		reso = os.Args[2]
	}

	det, err := ylnime.Detail(slug)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Detail] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("DETAIL", map[string]any{
		"slug":         det.Slug,
		"title":        det.Title,
		"episodeCount": det.EpisodeCount,
		"firstEpisode": det.Episodes[0],
	})

	st, err := ylnime.Stream(slug, det.Episodes[0], reso)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Stream] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("STREAM", st)
}
