/**
 * Lahelu Go Client CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [username]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"lahelu-go/lahelu"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	username := "bapak"
	if len(os.Args) > 1 && os.Args[1] != "" {
		username = os.Args[1]
	}

	user, err := lahelu.Stalk(username)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> Stalk] error: %v\n", err)
		os.Exit(1)
	}
	if ui, ok := user["userInfo"].(map[string]any); ok {
		printJSON("STALK: "+username, map[string]any{
			"userId":       ui["userId"],
			"username":     ui["username"],
			"totalPosts":   ui["totalPosts"],
			"totalUpvotes": ui["totalUpvotes"],
			"avatar":       ui["avatar"],
		})
	} else {
		printJSON("STALK: "+username, user)
	}

	memes, err := lahelu.SearchMeme("kucing", "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> SearchMeme] error: %v\n", err)
	} else {
		posts, _ := memes["postInfos"].([]any)
		var sample []map[string]any
		for i, p := range posts {
			if i >= 2 {
				break
			}
			if m, ok := p.(map[string]any); ok {
				sample = append(sample, map[string]any{
					"postId":       m["postId"],
					"title":        m["title"],
					"totalUpvotes": m["totalUpvotes"],
				})
			}
		}
		printJSON("SEARCH MEME: kucing", map[string]any{
			"count":  len(posts),
			"sample": sample,
		})
	}
}
