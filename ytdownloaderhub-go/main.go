/**
 * YTDownloaderHub Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [video-url]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"ytdownloaderhub-go/ytdl"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	health, err := ytdl.Health()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Health] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("HEALTH", health)

	if len(os.Args) > 1 && os.Args[1] != "" {
		info, err := ytdl.Info(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "[main.go -> Info] error: %v\n", err)
			os.Exit(1)
		}
		printJSON("INFO", info)
	}
}
