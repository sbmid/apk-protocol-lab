/**
 * Mindgrasp Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run .
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"mindgrasp-go/mindgrasp"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	tools := mindgrasp.Tools()
	liveCount := 0
	for _, t := range tools {
		if t.Live {
			liveCount++
		}
	}
	printJSON("TOOLS CATALOG", map[string]any{
		"total": len(tools),
		"live":  liveCount,
		"tools": tools[:5],
	})

	ans, err := mindgrasp.MathSolver("Find the derivative of x^3 + 2x", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> MathSolver] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("MATH SOLVER", map[string]any{"content": ans})
}
