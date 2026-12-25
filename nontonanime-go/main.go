/**
 * NontonAnime Go Client CLI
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

	"nontonanime-go/nontonanime"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	slug := "one-piece"
	if len(os.Args) > 1 && os.Args[1] != "" {
		slug = os.Args[1]
	}

	det, err := nontonanime.Detail(slug)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Detail] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("DETAIL", det)

	st, err := nontonanime.Stream(slug, 1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Stream] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("STREAM (EP 1)", map[string]any{
		"slug":    st.Slug,
		"episode": st.Episode.Title,
		"servers": st.Servers,
	})
}
