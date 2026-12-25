# Galaxy Arena Space Battles (Go Client)

A zero-dependency Go client for **Galaxy Arena Space Battles** (`com.cubyte.GalaxyArena.SpaceBattles`, PlayFab TitleId `F69AF`).

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.cubyte.GalaxyArena.SpaceBattles
- **Reference Gist:** https://gist.github.com/ayashiiiyo/aada9af75e308d626a0d0b8112c3cfb9

---

## Features

- **Guest Login** — `galaxyarena.Login(deviceID)` (`LoginWithAndroidDeviceID`).
- **Search Player by Exact Name** — `sess.SearchPlayer(displayName)`.
- **Stalk Account** — `sess.Stalk(playFabID)` (account info + `ArenaScore`, `Level`, `Victories`).
- **Leaderboards** — `sess.Leaderboard(stat, start, limit)` & `sess.AroundPlayer(id, stat, limit)`.
- **Title Data & Catalog Items** — `sess.TitleData()`, `sess.Catalog("1")`.
- **Server Time** — `sess.ServerTime()`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd galaxy-arena-go
go run . Odin
```

---

## Example Output Log

```json
=== GUEST LOGIN ===
{
  "newlyCreated": true,
  "playFabId": "B37AB8467AB47D9"
}

=== SERVER TIME ===
{
  "Time": "2026-12-25T01:56:02.721Z"
}

=== LEADERBOARD (ARENA SCORE TOP 3) ===
[
  { "Position": 0, "DisplayName": "Desconocido SRH", "PlayFabId": "CDC47658B1EC422A", "StatValue": 219 },
  { "Position": 1, "DisplayName": "Player 7492 Qjn/Y6XQ4Uux", "PlayFabId": "2B2A9B3A752D554B", "StatValue": 24 },
  { "Position": 2, "DisplayName": "Player 8668", "PlayFabId": "895740338EBE3ADE", "StatValue": 5 }
]

=== SEARCH PLAYER: Odin ===
{
  "created": "2025-12-03T20:47:05.658Z",
  "playFabId": "7A27105BC8DF86FB"
}
```

---

## Disclaimer

For educational and research purposes only.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
