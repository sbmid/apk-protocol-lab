# YLnime (Go Client)

A zero-dependency Go client for **YLnime** (`https://ylnime.com/`) — anime detail, episode listing, and direct MP4 stream extraction (`360p`–`1080p`).

- **Base URL:** https://ylnime.com/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/4fd041dea890ba693420e5d93c2c5e02

---

## Features

- **Anime Detail & Episode List** — `ylnime.Detail(slug)`.
- **Stream MP4 (`360p`–`1080p`)** — `ylnime.Stream(slug, episodeID, reso)` with automatic `~` base64-reverse link decoding.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd ylnime-go
go run . hotaru-yomeiri-sub-indo 720p
```

---

## Example Output Log

```json
=== DETAIL ===
{
  "episodeCount": 11,
  "firstEpisode": "al-154286-11",
  "slug": "hotaru-yomeiri-sub-indo",
  "title": "Hotaru no Yomeiri"
}

=== STREAM ===
{
  "slug": "hotaru-yomeiri-sub-indo",
  "episode": "al-154286-11",
  "resolution": "720p",
  "availableResolutions": ["720p"],
  "previousEpisode": "al-154286-10",
  "streams": [
    {
      "resolution": "720p",
      "server": "s3.animeverse.id",
      "type": "mp4",
      "url": "https://s3.animeverse.id/ro/0c1d-1797620228611.mp4"
    },
    {
      "resolution": "720p",
      "server": "pixeldrain.com",
      "type": "mp4",
      "url": "https://pixeldrain.com/api/file/or5KGg5V?download"
    }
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
