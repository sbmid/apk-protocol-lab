/**
 * Real Y2Mate Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [youtube-url]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"real-y2mate-go/y2mate"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	target := "https://www.youtube.com/watch?v=jNQXAC9IVRw"
	if len(os.Args) > 1 && os.Args[1] != "" {
		target = os.Args[1]
	}

	info, err := y2mate.VideoInfo(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> VideoInfo] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("VIDEO INFO (oEmbed)", map[string]any{
		"title":       info["title"],
		"author_name": info["author_name"],
	})

	blocked, err := y2mate.CheckBlocked(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> CheckBlocked] error: %v\n", err)
	} else {
		printJSON("DMCA CHECK", blocked)
	}

	policy, err := y2mate.AppPolicy(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> AppPolicy] error: %v\n", err)
	} else {
		printJSON("APP POLICY", policy)
	}
}
