/**
 * Free Fire Go Client CLI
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

	"free-fire-go/ff"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	ver, err := ff.GetVersion("1.132.1", "VN", "vi")
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> GetVersion] error: %v\n", err)
	} else {
		printJSON("SERVER VERSION (OB55)", ver)
	}

	guest, err := ff.CreateGuest()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> CreateGuest] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("GUEST ACCOUNT", map[string]any{
		"uid":         guest.UID,
		"openId":      guest.OpenID,
		"tokenType":   guest.TokenType,
		"hasToken":    guest.AccessToken != "",
		"expiresAt":   guest.ExpiresAt,
	})
}
