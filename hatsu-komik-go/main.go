/**
 * Hatsu Komik Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [query]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"hatsu-komik-go/hatsu"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	query := "blue lock"
	if len(os.Args) > 1 && os.Args[1] != "" {
		query = os.Args[1]
	}

	home, err := hatsu.Home()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Home] error: %v\n", err)
		os.Exit(1)
	}
	printJSON("HOME SUMMARY", map[string]any{
		"featured":    len(home.Featured),
		"new":         len(home.New),
		"updated":     len(home.Updated),
		"project":     home.Project.Total,
		"totalGenres": home.TotalGenres,
	})

	sr, err := hatsu.Search(query, 1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Search] error: %v\n", err)
	} else {
		limit := len(sr.Items)
		if limit > 3 {
			limit = 3
		}
		printJSON("SEARCH: "+query, map[string]any{"total": sr.Total, "sample": sr.Items[:limit]})
		if len(sr.Items) > 0 {
			slug := sr.Items[0].Slug
			det, err := hatsu.GetDetail(slug)
			if err != nil {
				fmt.Fprintf(os.Stderr, "[main.go -> GetDetail] error: %v\n", err)
			} else {
				printJSON("DETAIL: "+slug, map[string]any{
					"title":         det.Title,
					"type":          det.Type,
					"status":        det.Status,
					"isAdult":       det.IsAdult,
					"score":         det.Score,
					"chaptersCount": det.ChaptersCount,
				})
				if det.LatestChapter != nil {
					chNum := fmt.Sprint(det.LatestChapter.Number)
					ch, err := hatsu.GetChapter(slug, chNum)
					if err != nil {
						fmt.Fprintf(os.Stderr, "[main.go -> GetChapter] error: %v\n", err)
					} else {
						samplePages := ch.Pages
						if len(samplePages) > 2 {
							samplePages = samplePages[:2]
						}
						printJSON(fmt.Sprintf("CHAPTER %s", chNum), map[string]any{
							"totalPages":  ch.TotalPages,
							"prevChapter": ch.PrevChapter,
							"nextChapter": ch.NextChapter,
							"samplePages": samplePages,
						})
					}
				}
			}
		}
	}
}
