# Anime Play (Go Client)

A zero-dependency Go client for **Anime Play** (`https://anime-play.com/`) — random anime, anime detail, and episode stream/embed/download link extraction.

- **Base URL:** https://anime-play.com/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/4b04ed03840a9273af45b7cc6bcb8195

---

## Features

- **Random Anime** — `animeplay.Random()` via `/api/random` redirect.
- **Anime Detail** — `animeplay.Detail(slug)`.
- **Stream MP4, Embed & Download Links** — `animeplay.Stream(slug, episode)`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd anime-play-go
go run . frieren-season-1-fhcj
```

---

## Example Output Log

```json
=== RANDOM ===
{
  "slug": "heavy-object-afsa",
  "url": "https://anime-play.com/heavy-object-afsa"
}

=== DETAIL ===
{
  "slug": "frieren-season-1-fhcj",
  "title": "Frieren S1",
  "episodeCount": 28,
  "url": "https://anime-play.com/frieren-season-1-fhcj"
}

=== STREAM (EP 1) ===
{
  "slug": "frieren-season-1-fhcj",
  "episode": 1,
  "title": "Sousou no Frieren Episode 1",
  "serversCount": 7,
  "embedsCount": 8,
  "downloadsCount": 18,
  "sampleServers": [
    { "label": "Server 1", "quality": "720p", "mode": "video", "url": "https://6560.moldocloud.com/v/...", "worker": true },
    { "label": "Server 2", "quality": "720p", "mode": "video", "url": "https://6560.moldocloud.com/v/...", "worker": true }
  ]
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
