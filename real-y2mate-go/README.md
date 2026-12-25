# Real Y2Mate (Go Client)

A zero-dependency Go client for **Real Y2Mate** (`https://real-y2mate.com/`, `convert1s` v3 hub backend).

- **Base URL:** https://real-y2mate.com/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/daddfb223db6bcc2e73117456b6f3111

---

## Features

- **Resolve YouTube to MP3 / MP4** — `y2mate.Resolve(url, type, format, quality, bitrate)`.
- **Search YouTube & Playlist Items** — `y2mate.Search(query)`, `y2mate.Playlist(idOrURL)`.
- **Video Metadata** — `y2mate.VideoInfo(url)` via YouTube oEmbed.
- **DMCA Block Check & App Policy Check** — `y2mate.CheckBlocked(url)`, `y2mate.AppPolicy(url)`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd real-y2mate-go
go run . "https://www.youtube.com/watch?v=jNQXAC9IVRw"
```

---

## Example Output Log

```json
=== VIDEO INFO (oEmbed) ===
{
  "author_name": "jawed",
  "title": "Me at the zoo"
}

=== DMCA CHECK ===
{
  "blocked": false,
  "message": "This video is not currently subject to any DMCA takedown request.",
  "video_id": "jNQXAC9IVRw"
}

=== APP POLICY ===
{
  "appRequired": false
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
