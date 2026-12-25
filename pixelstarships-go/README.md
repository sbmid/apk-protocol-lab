# Pixel Starships (Go Client)

A zero-dependency Go client for **Pixel Starships** (`com.savysoda.pixelstarships`, `https://api.pixelstarships.com`) public XML APIs.

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.savysoda.pixelstarships
- **Reference Gist:** https://gist.github.com/ayashiiiyo/8033ed426874dfbed518fdc8a78324ee

---

## Features

- **Latest Version** — `pss.GetLatestVersion(deviceType)`.
- **Alliance Ranking** — `pss.ListAlliancesByRanking(skip, take)`.
- **Star Systems Catalog** — `pss.ListStarSystems()`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd pixelstarships-go
go run .
```

---

## Example Output Log

```json
=== LATEST VERSION ===
{
  "ClientBuild": "1.04",
  "MaintenanceMessage": "",
  "SettingId": "1"
}

=== TOP ALLIANCES ===
[
  { "AllianceId": "9343", "AllianceName": "Trek Federation", "Score": "283" },
  { "AllianceId": "23429", "AllianceName": "Red Barons", "Score": "240" },
  { "AllianceId": "43776", "AllianceName": "Summit", "Score": "108" }
]

=== STAR SYSTEMS ===
{
  "total": 55
}
```

---

## Disclaimer

For educational and research purposes only. All game names and trademarks belong to SavySoda.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
