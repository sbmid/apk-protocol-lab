# NontonAnime (Go Client)

A zero-dependency Go client for **NontonAnime** (`https://nontonanime.id/`) — anime detail, episode list with download links, and stream embed/direct MP4 extraction.

- **Base URL:** https://nontonanime.id/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/7d719be13da06dbdd0b0a750b637e86a

---

## Features

- **Anime Detail** — `nontonanime.Detail(slug)`.
- **Episode List & Download Links** — `nontonanime.Episodes(slug)`.
- **Stream Embed & Direct MP4** — `nontonanime.Stream(slug, episodeNumber)` with automatic `/stream/v2/<base64>` decoding.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd nontonanime-go
go run . one-piece
```

---

## Example Output Log

```json
=== DETAIL ===
{
  "slug": "one-piece",
  "title": "One Piece",
  "url": "https://nontonanime.id/anime/one-piece",
  "episodesAvailable": 1180
}

=== STREAM (EP 1) ===
{
  "episode": "Aku Luffy! Pria Yang Akan Menjadi Raja Bajak Laut!",
  "servers": [
    {
      "name": "HD-1",
      "embedUrl": "https://nontonanime.id/stream/v2/aHR0cHM6Ly9zdG9yYWdlLmFuaW1la2l0YS5vcmcvcm8vY2NhNC0xNzUyNDk2MTAyMTA1Lm1wNA==",
      "directUrl": "https://storage.animekita.org/ro/cca4-1752496102105.mp4",
      "format": "mp4",
      "host": "storage.animekita.org"
    }
  ],
  "slug": "one-piece"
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
