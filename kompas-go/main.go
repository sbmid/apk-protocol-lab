/**
 * Kompas Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [city]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"kompas-go/kompas"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	city := "jakarta"
	if len(os.Args) > 1 && os.Args[1] != "" {
		city = os.Args[1]
	}

	sm, err := kompas.Sitemap()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Sitemap] error: %v\n", err)
	} else {
		urls := sm.URLs
		if len(urls) > 3 {
			urls = urls[:3]
		}
		printJSON("SITEMAP", map[string]any{"total": sm.Total, "sample": urls})
	}

	mc, err := kompas.MostCommented()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> MostCommented] error: %v\n", err)
	} else {
		items := mc.Items
		if len(items) > 3 {
			items = items[:3]
		}
		printJSON("MOST COMMENTED", map[string]any{"total": mc.Total, "sample": items})
	}

	js, err := kompas.JadwalSholat(city)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> JadwalSholat] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("JADWAL SHOLAT: "+js.City, map[string]any{
		"today":        js.Today,
		"monthlyCount": len(js.Monthly),
		"url":          js.URL,
	})
}
