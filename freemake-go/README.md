# Freemake (Go Client)

A zero-dependency Go client for the **Freemake Online Video Downloader** (`https://m.freemake.com/free_video_downloader_keen/`).

- **Base URL:** https://m.freemake.com/free_video_downloader_keen/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/ed7d3826f9737c09e1bd182123974c07

---

## Features

- **Resolve YouTube Video** — Returns title, duration, thumbnail, and separate MP4/M4A streams.
- **Download URL by Quality** — Pick a specific quality (`1080p`, `720p`, `360p`, `audio`, `m4a`).
- **Extract YouTube Video ID** — Supports `watch`, `youtu.be`, `shorts`, `live`, `embed`, and raw 11-char IDs.
- **Platform & Format Catalog** — `freemake.Platforms()`, `freemake.Formats()`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

> **Notes / Limitations:**
> - **YouTube only**; other platforms are `NOT_LIVE`.
> - Separate video/audio streams (no merged MP3).
> - Resolved `googlevideo.com` URLs are temporary and IP-bound.

---

## Quick Start

```bash
cd freemake-go
go run . "https://www.youtube.com/watch?v=jNQXAC9IVRw"
```

---

## Example Output Log

Tested on `https://www.youtube.com/watch?v=jNQXAC9IVRw`:

```text
[main.go -> Resolve] error: NOT_LIVE: Freemake failed to resolve video (status: Failed)
```

*(Note: API responds and matches `fwd1`/`fwd2` cascade steps, but returned `status: Failed` from this test egress IP. Availability depends on Freemake's upstream backend and IP.)*

---

## Disclaimer

For educational and research purposes only.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
