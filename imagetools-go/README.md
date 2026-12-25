# ImageTools.org (Go Client)

A zero-dependency Go client for **ImageTools.org** (`https://www.imagetools.org/`) image extraction API, YouTube thumbnail builder, and local PNG pixel operations.

- **Base URL:** https://www.imagetools.org/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/51eab4fab66faf87238d15958eccba2d

---

## Features

- **Extract Images / Gallery Downloader** — `GET https://api.imagetools.org/api/extract-images?url=...` (shared extractor for Gallery, Pinterest, Reddit, Twitter).
- **YouTube Thumbnail Downloader** — Generates `maxres`, `sd`, `hq`, `mq`, and `default` thumbnail URLs.
- **Download Image** — Fetches raw image bytes.
- **Local PNG Ops (Go stdlib `image/png`)** — `Grayscale`, `Negate`, `Sepia`, `Threshold`, `CompressPNG`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

> **Notes / Limitations:**
> - Deskew / Liquid Rescale / Oil Paint / Annotate: `NOT_LIVE` (require ImageMagick WASM / font rasterizer).
> - Local image ops accept PNG input only.

---

## Quick Start

```bash
cd imagetools-go
go run . "https://en.wikipedia.org/wiki/Cat"
```

---

## Example Output Log

```text
=== YOUTUBE THUMBNAILS ===
{
  "videoId": "dQw4w9WgXcQ",
  "thumbnails": {
    "default": "https://img.youtube.com/vi/dQw4w9WgXcQ/default.jpg",
    "hq": "https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg",
    "maxres": "https://img.youtube.com/vi/dQw4w9WgXcQ/maxresdefault.jpg",
    "mq": "https://img.youtube.com/vi/dQw4w9WgXcQ/mqdefault.jpg",
    "sd": "https://img.youtube.com/vi/dQw4w9WgXcQ/sddefault.jpg"
  }
}
[main.go -> ExtractImages] error: IMAGETOOLSORG_EXTRACT_FAILED: HTTP 522
```

*(Note: `api.imagetools.org` origin timed out with Cloudflare HTTP 522 during live testing; YouTube thumbnail builder and local PNG ops run completely offline.)*

---

## Disclaimer

For educational and research purposes only.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
