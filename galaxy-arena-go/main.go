/**
 * Galaxy Arena Space Battles Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [displayName]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"galaxy-arena-go/galaxyarena"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	name := "Odin"
	if len(os.Args) > 1 && os.Args[1] != "" {
		name = os.Args[1]
	}

	sess, err := galaxyarena.Login(os.Getenv("GALAXY_ARENA_DEVICE_ID"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Login] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("GUEST LOGIN", map[string]any{
		"playFabId":    sess.PlayFabID,
		"newlyCreated": sess.NewlyCreated,
	})

	if t, err := sess.ServerTime(); err == nil {
		printJSON("SERVER TIME", t)
	}

	if board, err := sess.Leaderboard("ArenaScore", 0, 3); err == nil {
		printJSON("LEADERBOARD (ARENA SCORE TOP 3)", board["Leaderboard"])
	}

	if acc, err := sess.SearchPlayer(name); err == nil {
		if ai, ok := acc["AccountInfo"].(map[string]any); ok {
			printJSON("SEARCH PLAYER: "+name, map[string]any{
				"playFabId": ai["PlayFabId"],
				"created":   ai["Created"],
			})
		}
	}
}
