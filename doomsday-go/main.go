/**
 * Doomsday: Last Survivors Go Client CLI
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

	"doomsday-go/doomsday"
)

func main() {
	guest, err := doomsday.CreateGuest()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> CreateGuest] error: %v\n", err)
		os.Exit(1)
	}
	b, _ := json.MarshalIndent(map[string]any{
		"account":     guest.Account,
		"guestId":     guest.GuestID,
		"hasToken":    guest.AccessToken != "",
		"opcodeCount": len(doomsday.Opcodes),
	}, "", "  ")
	fmt.Printf("\n=== GUEST LOGIN ===\n%s\n", string(b))
}
