# Doomsday: Last Survivors (Go Client)

A zero-dependency Go client for **Doomsday: Last Survivors** (`com.igg.android.doomsdaylastsurvivors`, v1.64.0) GPC HMAC-SHA256 guest authentication and opcode reference.

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.igg.android.doomsdaylastsurvivors
- **Reference Gist:** https://gist.github.com/ayashiiiyo/91c28c39be9c19077882123a91637155

---

## Features

- **Guest Login** — `doomsday.CreateGuest()` using IGG GPC HMAC-SHA256 signature & SHA-256 `Digest` headers.
- **Opcodes Reference** — `doomsday.Opcodes` map for player show info, lord info, kill/battle stats, city info, rank board, hero/pet query, troop equip, Pompeii info, social like, growth info, arena rank, and guild search invitee.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd doomsday-go
go run .
```

---

## Example Output Log

```json
=== GUEST LOGIN ===
{
  "account": 2188656351,
  "guestId": "25ee5a10-d072-48a9-999f-8c5acead5ce5",
  "hasToken": true,
  "opcodeCount": 24
}
```

---

## Disclaimer

For educational and research purposes only. All game names and trademarks belong to IGG.COM.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
