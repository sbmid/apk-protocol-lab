/**
 * Pixel Starships Go Client CLI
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

	"pixelstarships-go/pss"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	ver, err := pss.GetLatestVersion("DeviceTypeAndroid")
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> GetLatestVersion] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("LATEST VERSION", map[string]string{
		"SettingId":          ver["SettingId"],
		"ClientBuild":        ver["MinimumClientVersion"],
		"MaintenanceMessage": ver["MaintenanceMessage"],
	})

	alliances, err := pss.ListAlliancesByRanking(0, 3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> ListAlliancesByRanking] error: %v\n", err)
	} else {
		var sample []map[string]string
		for _, a := range alliances {
			sample = append(sample, map[string]string{
				"AllianceId":   a["AllianceId"],
				"AllianceName": a["AllianceName"],
				"Score":        a["Score"],
			})
		}
		printJSON("TOP ALLIANCES", sample)
	}

	stars, err := pss.ListStarSystems()
	if err == nil {
		printJSON("STAR SYSTEMS", map[string]any{"total": len(stars)})
	}
}
