# Unison League (Go Client)

A zero-dependency Go client for **Unison League** (`en.co.atm.unison`) anonymous Limipedia catalogs.

- **Google Play Store:** https://play.google.com/store/apps/details?id=en.co.atm.unison
- **Reference Gist:** https://gist.github.com/ayashiiiyo/e9c6f0a4eddd917ef354db3c6ee64501

---

## Features

- **Equip List** — `unison.EquipList(categoryCode, rarity)` (`1`=weapon, `23`=protector, `4`=monster; `R`/`SR`/`SSR`/`UR`).
- **Ability List** — `unison.AbilityList()`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

> **Notes / Limitations:**
> - **Stalk Account / Search by User ID / Friend Search / Guild Info / Guild Member List:** Require a caller-supplied guest session and private `authSharedHashKey` + `certifyMeta` (not bundled).
> - **Rankings / History:** `NOT_LIVE`.

---

## Quick Start

```bash
cd unisonleague-go
go run .
```

---

## Example Output Log

```text
[main.go -> EquipList] error: Get "https://limipedia.en.unisonleague.com/equip_list/1_UR.html": dial tcp: lookup limipedia.en.unisonleague.com: no such host
```

*(Note: `limipedia.en.unisonleague.com` did not resolve from this test DNS/egress.)*

---

## Disclaimer

For educational and research purposes only. All game names and trademarks belong to Ateam Inc.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
