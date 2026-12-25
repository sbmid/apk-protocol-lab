/**
 * Unison League Go Client CLI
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

	"unisonleague-go/unison"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	equips, err := unison.EquipList(1, "UR")
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> EquipList] error: %v\n", err)
		os.Exit(1)
	}
	sample := equips
	if len(sample) > 5 {
		sample = sample[:5]
	}
	printJSON("EQUIP LIST (WEAPON UR)", map[string]any{
		"total":  len(equips),
		"sample": sample,
	})

	abilities, err := unison.AbilityList()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> AbilityList] error: %v\n", err)
	} else {
		aSample := abilities
		if len(aSample) > 5 {
			aSample = aSample[:5]
		}
		printJSON("ABILITY LIST", map[string]any{
			"total":  len(abilities),
			"sample": aSample,
		})
	}
}
