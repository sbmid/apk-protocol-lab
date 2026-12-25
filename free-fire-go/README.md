# Free Fire (Go Client)

A zero-dependency Go client for **Free Fire** (`com.dts.freefireth`, v1.132.1 / OB55). It implements Garena MSDK guest registration, OAuth token granting, AES-128-CBC encrypted protobuf requests, player search, full profile stalking, and cross-cluster lookup using only the Go standard library.

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.dts.freefireth
- **Reference Gist:** https://gist.github.com/ayashiiiyo/354fe5d1eb62d77bb57bbf91fa7fcb30

---

## Features

- **Guest Account & Game Registration** — Generates a Garena guest account (`uid`, `password`, `openId`, `accessToken`) and registers it in-game via `MajorRegister` (OB55 payload).
- **Login** — Authenticates via `MajorLogin` and returns `accountId`, JWT `token`, `serverUrl`, `lockRegion`, and server key/iv.
- **Search Players** — Nickname search via `FuzzySearchAccountByName` (max 10 results).
- **Full Profile Stalking** — Fetches player details via `GetPlayerPersonalShow` (basic info, clan, clan leader, pet, signature, credit score, and mode stats).
- **Cross-Cluster Lookup** — Queries across `IND`, `EUROPE`, and `US` clusters using `ff.Lookup`.
- **Server Version Check** — Fetches live remote version metadata via `ff.GetVersion`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Architecture

| File | Responsibility |
| --- | --- |
| `ff/proto.go` | Pure-Go protobuf wire encoder/decoder with offset scanning. |
| `ff/crypto.go` | AES-128-CBC (PKCS#7), HMAC-SHA256 signing, SHA-256 password generation, and `openId` XOR helper. |
| `ff/types.go` | Typed structs for `Guest`, `Session`, `SearchResult`, `Profile`, `LookupResult`, and `Options`. |
| `ff/client.go` | HTTP client (`GetVersion`, `CreateGuest`, `GrantToken`, `RegisterGame`, `CreateAccount`, `Login`, `Search`, `Stalk`, `Lookup`). |
| `main.go` | Runnable CLI demo verifying version check and guest creation. |

---

## Quick Start

```bash
cd free-fire-go
go run .
```

Build a standalone binary:

```bash
go build -o freefire .
./freefire
```

---

## Example Output Log

```json
=== SERVER VERSION (OB55) ===
{
  "code": 2,
  "country_code": "ID",
  "is_server_open": true,
  "latest_release_version": "OB56",
  "multi_region": "VN",
  "server_time": 1798159128,
  "space_required_in_GB": 1.48
}

=== GUEST ACCOUNT ===
{
  "expiresAt": 1799455129,
  "hasToken": true,
  "openId": "5e6bcede6d40b136fa8074aba98e53c5",
  "tokenType": "Bearer",
  "uid": 8613311931
}
```

---

## Disclaimer

For educational and research purposes only. All game names, trademarks, and services belong to their respective owners.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
