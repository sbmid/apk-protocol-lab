/**
 * Sea War: Uboat Raid Go CLI
 * Author: Azrial Galih Prasetyo
 * Instagram: @al.sebirumatahari_
 * Telegram: @sbmshop
 *
 * Requirements: Go >= 1.21 (zero external dependencies)
 * Usage: go run . [prefix]
 */
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"sea-war-uboat-raid-go/seawar"
)

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("\n=== %s ===\n%s\n", label, string(b))
}

func main() {
	prefix := "Abel"
	if len(os.Args) > 1 && os.Args[1] != "" {
		prefix = os.Args[1]
	}

	res, err := seawar.LoginAsGuest(nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> LoginAsGuest] error: %v\n", err)
		os.Exit(1)
	}
	defer res.Session.Close()

	printJSON("GUEST LOGIN", map[string]any{
		"server_id": res.Auth.ServerID,
		"user_id":   res.Auth.UserID,
		"loginName": res.Identity.LoginName,
		"me_name":   res.Me.Name,
		"me_power":  res.Me.Power,
	})

	servers, err := seawar.GetServerList(res.Startup.AuthAddr, res.Identity.UDID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> GetServerList] error: %v\n", err)
	} else {
		printJSON("SERVER LIST (keys)", map[string]any{"keys": len(servers)})
	}

	names, err := res.Session.SearchName(prefix, 0, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> SearchName] prefix=%q error: %v\n", prefix, err)
	} else {
		limit := len(names.List)
		if limit > 5 {
			limit = 5
		}
		printJSON("SEARCH NAME: "+prefix, map[string]any{"type": names.Type, "total": len(names.List), "sample": names.List[:limit]})
	}

	users, err := res.Session.SearchUsers(prefix)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> SearchUsers] prefix=%q error: %v\n", prefix, err)
	} else {
		limit := len(users)
		if limit > 5 {
			limit = 5
		}
		printJSON("SEARCH USERS: "+prefix, users[:limit])
	}

	if len(users) > 0 {
		targetID := users[0].ID
		info, err := res.Session.UserInfo(targetID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[main.go -> UserInfo] id=%d error: %v\n", targetID, err)
		} else {
			printJSON("USER INFO (CROSS SERVER)", map[string]any{
				"id":           info.ID,
				"name":         info.Name,
				"homeServerId": info.HomeServerID,
				"power":        info.Power,
				"hqLevel":      info.HQLevel,
				"alliance":     info.Alliance,
			})
		}

		stats, err := res.Session.UserStatistics(targetID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[main.go -> UserStatistics] id=%d error: %v\n", targetID, err)
		} else {
			limit := len(stats.Infos)
			if limit > 5 {
				limit = 5
			}
			printJSON("USER STATISTICS", map[string]any{"userId": stats.UserID, "total": len(stats.Infos), "sample": stats.Infos[:limit]})
		}
	}

	rank, err := res.Session.PowerRanklist(0, 5)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> PowerRanklist] error: %v\n", err)
	} else {
		printJSON("POWER RANKLIST (TOP 5)", rank)
	}

	alliances, err := res.Session.SearchAlliance(prefix, 0, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> SearchAlliance] prefix=%q error: %v\n", prefix, err)
	} else {
		limit := len(alliances.List)
		if limit > 5 {
			limit = 5
		}
		printJSON("SEARCH ALLIANCE: "+prefix, map[string]any{"type": alliances.Type, "total": len(alliances.List), "sample": alliances.List[:limit]})
	}

	alList, err := res.Session.AllianceList()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[main.go -> AllianceList] error: %v\n", err)
	} else {
		limit := len(alList)
		if limit > 5 {
			limit = 5
		}
		printJSON("ALLIANCE LIST", map[string]any{"total": len(alList), "sample": alList[:limit]})
	}

	var firstAllianceID int32
	if alliances != nil && len(alliances.List) > 0 {
		firstAllianceID = alliances.List[0].AllianceID
	} else if len(alList) > 0 {
		firstAllianceID = alList[0].AllianceID
	}
	if firstAllianceID != 0 {
		members, err := res.Session.AllianceMembers(firstAllianceID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[main.go -> AllianceMembers] id=%d error: %v\n", firstAllianceID, err)
		} else {
			limit := len(members.Members)
			if limit > 5 {
				limit = 5
			}
			printJSON(fmt.Sprintf("ALLIANCE MEMBERS (%d)", firstAllianceID), map[string]any{
				"allianceName": members.Brief.Name,
				"total":        len(members.Members),
				"sample":       members.Members[:limit],
			})
		}
	}
}
