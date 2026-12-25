# YTDownloaderHub (Go Client)

A zero-dependency Go client for **YTDownloaderHub** (`https://ytdownloaderhub.com/`).

- **Base URL:** https://ytdownloaderhub.com/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/71c79c36075461103030263ec7b807e7

---

## Features

- **Facebook, Instagram (Video/Reel), Twitter/X, Pinterest, Reddit** video info & download.
- **MP3 / M4A Audio Download** via format options (`audio:mp3`, `audio:m4a`).
- **Job Status / Cancel / Wait** — `JobStatus`, `CancelJob`, `WaitJob`, `FileURL`.
- **Health Check** — `Health()`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

> **Notes / Limitations:**
> - **YouTube:** Mostly paused upstream (cached popular videos only).
> - **TikTok:** `NOT_LIVE`.
> - Limits: max 500 MB/file, up to 2 hours, public links only.

---

## Quick Start

```bash
cd ytdownloaderhub-go
go run . "https://www.instagram.com/reel/DgqS9NSgJB0"
```

---

## Example Output Log

```json
=== HEALTH ===
{
  "downloads_ready": true,
  "ok": true,
  "service": "ytdownloaderhub"
}

=== INFO ===
{
  "platform": "instagram",
  "title": "Video by nasagoddard",
  "uploader": "NASA Goddard",
  "options": [
    {
      "format_id": "video:dash-976921841960622v+dash-975995625386577a",
      "label": "720p HD • MP4 with audio",
      "kind": "video+audio",
      "ext": "mp4",
      "filesize_mb": 9.13
    },
    {
      "format_id": "audio:mp3",
      "label": "Audio • MP3",
      "kind": "audio-only",
      "ext": "mp3"
    },
    {
      "format_id": "audio:m4a",
      "label": "Audio • M4A",
      "kind": "audio-only",
      "ext": "m4a",
      "filesize_mb": 0.49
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
