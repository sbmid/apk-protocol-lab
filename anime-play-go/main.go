/**
 * Anime Play Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [slug]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"anime-play-go/animeplay"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	slug := "frieren-season-1-fhcj"
	if len(os.Args) > 1 && os.Args[1] != "" {
		slug = os.Args[1]
	}

	rnd, err := animeplay.Random()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Random] error: %v\n", err)
	} else {
		printJSON("RANDOM", rnd)
	}

	det, err := animeplay.Detail(slug)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Detail] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("DETAIL", det)

	st, err := animeplay.Stream(slug, 1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Stream] error: %v\n", err)
		os.Exit(1)
	}
	servers := st.Servers
	if len(servers) > 2 {
		servers = servers[:2]
	}
	printJSON("STREAM (EP 1)", map[string]any{
		"slug":           st.Slug,
		"episode":        st.Episode,
		"title":          st.Title,
		"serversCount":   len(st.Servers),
		"embedsCount":    len(st.Embeds),
		"downloadsCount": len(st.Downloads),
		"sampleServers":  servers,
	})
}
