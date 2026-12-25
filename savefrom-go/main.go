/**
 * SaveFrom Go Client CLI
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

	"savefrom-go/savefrom"
)

func main() {
	target := "https://www.youtube.com/watch?v=jNQXAC9IVRw"
	if len(os.Args) > 1 && os.Args[1] != "" {
		target = os.Args[1]
	}

	res, err := savefrom.Convert(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Convert] error: %v\n", err)
		os.Exit(1)
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(b))
}
