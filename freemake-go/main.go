/**
 * Freemake Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [youtube-url-or-id]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"freemake-go/freemake"
)

func main() {
	target := "https://www.youtube.com/watch?v=jNQXAC9IVRw"
	if len(os.Args) > 1 && os.Args[1] != "" {
		target = os.Args[1]
	}

	res, err := freemake.Resolve(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Resolve] error: %v\n", err)
		os.Exit(1)
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(b))
}
