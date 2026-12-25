<div align="center">

# apk-protocol-lab

**Lightweight, zero-dependency Go protocol clients derived from Android APK & Web API reverse engineering.**

[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.21-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Dependencies](https://img.shields.io/badge/Dependencies-Zero-2EA043?style=flat-square)](./README.md)
[![License](https://img.shields.io/github/license/sbmid/apk-protocol-lab?style=flat-square)](./LICENSE)
[![Last Commit](https://img.shields.io/github/last-commit/sbmid/apk-protocol-lab?style=flat-square)](https://github.com/sbmid/apk-protocol-lab/commits/main)

</div>

---

## Overview

`apk-protocol-lab` is a Go-only monorepo collecting clean, standalone, zero-dependency clients for **Android APKs, mobile games, and Web APIs**. Every module relies strictly on the **Go standard library** — no third-party packages, no heavy runtimes, and single-binary builds out of the box.

### Why This Repo Exists

- **Zero External Dependencies** — Built purely with Go stdlib (`net`, `net/http`, `crypto/*`, `encoding/*`).
- **Single-Binary Ready** — Run directly with `go run .` or compile into a tiny native executable.
- **Self-Contained Modules** — Each project ships with its own `go.mod`, typed Go API, runnable CLI demo, and verified output logs.
- **Live Verified** — Tested against live endpoints before being added to the catalog.

---

## Catalog

| Project | Capabilities | Status | Module |
| --- | --- | --- | --- |
| **Sea War: Uboat Raid** | Guest login, player search, cross-server stalk, stats, power ranklist, alliance & members, server list | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`sea-war-uboat-raid-go`](./sea-war-uboat-raid-go) |
| **Free Fire** | Guest register, login (JWT), fuzzy search, full profile stalk, cross-cluster lookup (`IND`/`EUROPE`/`US`), version check | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`free-fire-go`](./free-fire-go) |
| **Hatsu Komik** | Home sections, genres, quick/title search, catalog filters, browse by genre, detail, chapter list & CDN images | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`hatsu-komik-go`](./hatsu-komik-go) |
| **Mindgrasp** | Tools catalog (15 live), summarizer, transcriber, notes, flashcards, quiz, paraphraser, grammar, math solver, essay/thesis/academic writer | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`mindgrasp-go`](./mindgrasp-go) |
| **iNews** | RSS & channel feeds, sitemap (177), search news, audio MP3 extraction, live TV embed (iNews) | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`inews-go`](./inews-go) |
| **Kompas** | Sitemap (51), most commented (JSON), jadwal sholat (daily & monthly), channels constant | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`kompas-go`](./kompas-go) |
| **Freemake** | Resolve YouTube video, metadata & thumbnail, MP4/M4A download URLs by quality, ID extractor | ![Status](https://img.shields.io/badge/status-egress--dependent-d29922?style=flat-square) | [`freemake-go`](./freemake-go) |
| **YTDownloaderHub** | Facebook/Instagram/Twitter/Pinterest/Reddit video download, MP3/M4A audio, job status/cancel | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`ytdownloaderhub-go`](./ytdownloaderhub-go) |
| **ImageTools.org** | Extract images API (gallery/Pinterest/Reddit/Twitter), YouTube thumbnails, local PNG ops (grayscale/negate/sepia/threshold/compress) | ![Status](https://img.shields.io/badge/status-partial%20(522)-d29922?style=flat-square) | [`imagetools-go`](./imagetools-go) |
| **YLnime** | Anime detail, episode list, MP4 streams (`360p`–`1080p`) with link decoder | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`ylnime-go`](./ylnime-go) |
| **CNN Indonesia** | RSS & channel feeds, sitemap index, channels constant | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`cnnindonesia-go`](./cnnindonesia-go) |
| **SEOmator** | 25 SEO tools: DA/PA, backlinks, keywords, SERP, AI Overview/Mode, meta tags, redirect, robots, sitemap, crawl, schema, slug | ![Status](https://img.shields.io/badge/status-endpoint--check-d29922?style=flat-square) | [`seomator-go`](./seomator-go) |
| **Google Finance** | Quote URL builder, search suggestions, finance news search (Google News RSS) | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`google-finance-go`](./google-finance-go) |
| **NontonAnime** | Anime detail, episode list & downloads, stream embed & decoded direct MP4 | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`nontonanime-go`](./nontonanime-go) |
| **Unison League** | Anonymous Limipedia equip & ability catalogs (guest stalk/guild require caller config) | ![Status](https://img.shields.io/badge/status-dns--check-d29922?style=flat-square) | [`unisonleague-go`](./unisonleague-go) |
| **Anime Play** | Random anime, anime detail, episode MP4/embed/download links | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`anime-play-go`](./anime-play-go) |
| **Real Y2Mate** | Resolve YouTube MP3/MP4, search, playlist, oEmbed metadata, DMCA & app policy check | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`real-y2mate-go`](./real-y2mate-go) |
| **Summoners War** | Encrypted gateway (AES-128-CBC + zlib), server discovery (6 regions), version info, server status | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`summonerswar-go`](./summonerswar-go) |
| **Doomsday: Last Survivors** | GPC HMAC-SHA256 guest login & protocol opcodes map | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`doomsday-go`](./doomsday-go) |
| **Weathernews** | News topics, tab menu, live camera detail, regional forecast video URLs | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`weathernews-go`](./weathernews-go) |
| **SaveFrom** | HMAC-SHA256 v2 request signing & URL converter (`api-wh.savefrom.co.id`) | ![Status](https://img.shields.io/badge/status-sign--check-d29922?style=flat-square) | [`savefrom-go`](./savefrom-go) |
| **Pintarnya** | Search jobs, filters, similar/employer jobs, categories, locations, suggestions, home sections | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`pintarnya-go`](./pintarnya-go) |
| **Lahelu** | Search meme, hashtag/topic/user posts, stalk account, topics, comments & replies, trending categories | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`lahelu-go`](./lahelu-go) |
| **Pixel Starships** | Latest version, alliance ranking, star systems catalog (XML API) | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`pixelstarships-go`](./pixelstarships-go) |
| **Galaxy Arena Space Battles** | PlayFab guest login, exact player search, stalk stats, leaderboards (Arena/Level/Victories), catalog, server time | ![Live](https://img.shields.io/badge/status-live-2EA043?style=flat-square) | [`galaxy-arena-go`](./galaxy-arena-go) |

---

## Quick Start

### Prerequisites

- **Go >= 1.21** (tested on `go1.26.0`)
- Active internet connection for live requests

### Run Any Module

```bash
git clone https://github.com/sbmid/apk-protocol-lab.git
cd apk-protocol-lab/<module-folder>
go run .
```

Example:

```bash
cd sea-war-uboat-raid-go
go run . Abel
```

Build a standalone binary:

```bash
go build -o app .
```

---

## Standards & Conventions

- **Go Only** — All modules in this monorepo are implemented exclusively in Go.
- **Zero Dependencies** — Prefer Go standard library implementations over external packages.
- **Documented & Logged** — Every module includes an English `README.md` with its feature list, API reference, and real example output logs.
- **Clean Git History** — Compiled binaries (`*.exe`), APK archives (`*.apk`, `*.xapk`), logs, and `.env` files are excluded via `.gitignore`.

---

## Disclaimer

This repository is strictly for **educational, research, and interoperability purposes**. All application names, trademarks, assets, and backend services belong to their respective owners. Users are responsible for complying with the applicable Terms of Service.

---

## License

Licensed under the terms in [`LICENSE`](./LICENSE).

## Author

**Azrial Galih Prasetyo**
- Instagram: [`@al.sebirumatahari_`](https://instagram.com/al.sebirumatahari_)
- Telegram: [`@sbmshop`](https://t.me/sbmshop)
