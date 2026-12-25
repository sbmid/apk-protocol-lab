/**
 * Summoners War Go Client CLI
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

	"summonerswar-go/sw"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	loc, err := sw.GetLocations()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> GetLocations] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("SERVER DISCOVERY (LOCATIONS)", map[string]any{
		"country_code": loc["country_code"],
		"tvalue":       loc["tvalue"],
		"servers":      loc["server_url_list"],
	})

	if list, ok := loc["server_url_list"].([]any); ok && len(list) > 0 {
		first, _ := list[0].(map[string]any)
		if verURL, ok := first["version"].(string); ok && verURL != "" {
			if ver, err := sw.GetVersionInfo(verURL); err == nil {
				printJSON("VERSION INFO", ver)
			}
		}
		if stURL, ok := first["status"].(string); ok && stURL != "" {
			if st, err := sw.GetServerStatus(stURL); err == nil {
				printJSON("SERVER STATUS", st)
			}
		}
	}
}
