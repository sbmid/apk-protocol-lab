# Sea War: Uboat Raid (Go Client)

A zero-dependency Go client for **Sea War: Uboat Raid** (`com.bw.ud.googleplay`, v1.178.0 / game code `b2`). It implements the game's native HTTP startup/authentication flow and TCP gate protocol directly using the Go standard library.

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.bw.ud.googleplay
- **Reference Gist:** https://gist.github.com/ayashiiiyo/bdb6b887df3b6abfd58dc6743283f1ca

---

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Requirements](#requirements)
- [Quick Start](#quick-start)
- [Library Usage](#library-usage)
- [API Reference](#api-reference)
- [Protocol Notes](#protocol-notes)
- [Disclaimer](#disclaimer)
- [Author](#author)

---

## Features

- **Guest Login** — Automatically generates a client-format guest identity (`anonymous:name<udid>.2`), fetches production startup configuration, authenticates via `/auth`, and logs into the TCP gate server.
- **Server List** — Retrieves region and server/zone metadata from `/serverlist` without requiring an auth token.
- **Search Player by Name Prefix** — Prefix-based player search (`SEARCH_NAME_REQ` / cmd `318`), returning up to 50 `{ name, id }` matches.
- **Search Users Brief Info** — Brief player search (`SEARCH_USERS_REQ` / cmd `343`) including power, kill count, HQ level, server ID, and alliance info.
- **Cross-Server Account Stalk** — Fetches full player profiles (`USER_INFO_REQ` / cmd `60`) across servers within the same region (verified reading a server `128` player from a server `649` guest session).
- **User Statistics** — Retrieves player statistics entries (`USER_STATISTICS` / cmd `423`).
- **Power Ranklist** — Fetches top players by power for the current login server (`POWER_RANKLIST` / cmd `135`).
- **Search Alliance** — Prefix-based alliance search (`SEARCH_ALLIANCE` / cmd `353`).
- **Alliance List & Members** — Lists alliances on the login server (`ALLIANCE_LIST` / cmd `50`) and retrieves full member rosters (`ALLIANCE_MEMBER` / cmd `58`) including coordinates `(x, y)`, force, weekly donate/help, and last offline timestamp.

---

## Architecture

| File | Responsibility |
| --- | --- |
| `seawar/pike.go` | Stream cipher implementation (`Pike`) used to encrypt/decrypt TCP gate frames after `SESSION_CTRL_NTF`. |
| `seawar/codec.go` | Big-endian SPack `Reader`/`Writer`, generic `ListOf[T]` decoder, and pure-Go LZ4 block decompression. |
| `seawar/types.go` | Typed structs with JSON tags for all HTTP and TCP responses (`UserInfo`, `RankInfo`, `AllianceBrief`, `AllianceMember`, etc.). |
| `seawar/client.go` | HTTP endpoints (`GetStartup`, `GetServerList`, `GuestAuth`, `GetRoleList`), `Session` TCP gate client with heartbeat & mutex-safe writes, and `LoginAsGuest` helper. |
| `main.go` | Runnable CLI demo exercising all supported endpoints and printing structured JSON output. |

---

## Requirements

- **Go >= 1.21** (tested with `go1.26.0 windows/amd64`)
- **Zero external dependencies**

---

## Quick Start

Run the CLI demo directly:

```bash
cd sea-war-uboat-raid-go
go run . Abel
```

Build a standalone executable:

```bash
go build -o seawar .
./seawar Abel
```

On Windows PowerShell:

```powershell
go build -o seawar.exe .
.\seawar.exe Abel
```

---

## Library Usage

```go
package main

import (
	"fmt"
	"log"

	"sea-war-uboat-raid-go/seawar"
)

func main() {
	// Pass nil to generate a new guest identity, or pass a saved *seawar.GuestIdentity
	res, err := seawar.LoginAsGuest(nil)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Session.Close()

	fmt.Printf("Logged in as %s (server %d, power %d)\n", res.Me.Name, res.Auth.ServerID, res.Me.Power)

	servers, err := seawar.GetServerList(res.Startup.AuthAddr, res.Identity.UDID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Server list keys: %d\n", len(servers))

	users, err := res.Session.SearchUsers("Abel")
	if err != nil {
		log.Fatal(err)
	}
	if len(users) > 0 {
		info, err := res.Session.UserInfo(users[0].ID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Target: %s | Server: %d | Power: %d\n", info.Name, info.HomeServerID, info.Power)
	}
}
```

---

## API Reference

### Package-Level Functions

- `NewGuestIdentity() GuestIdentity` — Generates a randomized guest identity compatible with the official client format.
- `GetStartup(udid string) (*StartupResponse, error)` — Fetches production configuration (`AuthAddr`, gate `AddrList`).
- `GetServerList(authAddr, udid string) (map[string]any, error)` — Fetches available regions and servers.
- `GuestAuth(authAddr string, identity GuestIdentity) (*AuthResponse, error)` — Authenticates via `POST /auth` and returns a short-lived token and target server ID.
- `GetRoleList(authAddr string, identity GuestIdentity, auth *AuthResponse) (map[string]any, error)` — Retrieves roles bound to the account.
- `LoginAsGuest(identity *GuestIdentity) (*LoginResult, error)` — Executes startup -> auth -> TCP gate login in sequence.

### `Session` Methods

- `Login(serverID int16) (*UserInfo, error)` — Performs TCP gate handshake, enables Pike encryption, sends `LOGIN_REQ`, and starts the 20s heartbeat goroutine.
- `SearchName(prefix string, typ, mode int16) (*SearchNameResult, error)` — Prefix search returning up to 50 `{ name, id }` entries.
- `SearchUsers(prefix string) ([]SearchUserBrief, error)` — Brief user search with alliance, server, power, and HQ level.
- `UserInfo(id int64) (*UserInfo, error)` — Full player profile (cross-server within the region; sensitive total-pay fields are omitted).
- `UserStatistics(id int64) (*UserStatistics, error)` — Player statistics entries (`{ type, value }`).
- `PowerRanklist(start, count int32) ([]RankInfo, error)` — Top players by power on the login server.
- `SearchAlliance(prefix string, typ, mode int16) (*SearchAllianceResult, error)` — Prefix search for alliances.
- `AllianceList() ([]AllianceBrief, error)` — Lists alliances on the login server.
- `AllianceMembers(allianceID int32) (*AllianceMembersResult, error)` — Returns alliance brief and full member roster.
- `Close()` — Closes the TCP connection and stops the heartbeat goroutine.

---

## Protocol Notes

- **Framing:** Big-endian SPack framing with 2-byte length header (or 4-byte extended length when the 2-byte prefix is `0xffff`).
- **Encryption:** Asymmetric uplink/downlink `Pike` stream ciphers negotiated via `SESSION_CTRL_NTF` (cmd `10012`).
- **Compression:** Compressed server frames (`cmd 777` and `cmd 1342`) are automatically decompressed with the built-in LZ4 block decoder.
- **Auth Token Lifetime:** `/auth` tokens are short-lived; gate login must follow immediately (handled automatically by `LoginAsGuest`).
- **`account_id` Type:** The `/auth` endpoint returns `account_id` as a JSON string, so `AuthResponse.AccountID` is typed as `any`.
- **Server Scope:** `PowerRanklist`, `AllianceList`, and `SearchAlliance` are scoped to the login server, while `UserInfo` works cross-server within the same region.

---

## Disclaimer

For educational and research purposes only. All game names, trademarks, and protocols belong to their respective owners.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
