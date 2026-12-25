# iNews (Go Client)

A zero-dependency Go client for **iNews.id** (`https://www.inews.id/`) — anonymous public access, no account or secret required.

- **Base URL:** https://www.inews.id/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/a5ad78fe9f5989f8c269bed27f698ea7

---

## Features

- **RSS & Channel Feeds** — Latest articles via `/feed` or `/feed/<channel>`.
- **Sitemap Index** — Lists child sitemaps via `/sitemap.xml`.
- **Search News** — Query news via `/api/v1/search` with offset pagination & channel filter.
- **Audio MP3 Extraction** — Extracts `audio.mncportal.id` MP3 URLs by article ID.
- **Live TV Embed** — Static iNews embed URL (`https://embed.rctiplus.com/live/inews/inewsid`) & channel notes.
- **Channels & Multimedia Constants** — `inews.Channels`, `inews.Multimedia`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

> **Notes / Limitations:**
> - **RCTI / MNC TV / GTV streaming:** `UNVERIFIED` (Cloudflare-gated).
> - **Live & Short HLS:** Region-blocked / geo-gated outside ID egress.
> - **Account / Comments / Polling:** Not probed.

---

## Quick Start

```bash
cd inews-go
go run .
```

Or pass a specific channel slug:

```bash
go run . finance
```

---

## Example Output Log

```json
=== RSS FEED ===
{
  "channel": "",
  "count": 50,
  "sample": [
    {
      "id": "1603048",
      "title": "Bebi Romeo Idap Prediabetes, Pasrah Jatah Makan Mi Ayam Dibatasi Meisya Siregar",
      "url": "https://www.inews.id/lifestyle/seleb/bebi-romeo-idap-prediabetes-pasrah-jatah-makan-mi-ayam-dibatasi-meisya-siregar",
      "publishedAt": "Fri, 25 Dec 2026 07:30:00 +0700"
    }
  ]
}

=== SITEMAP ===
{
  "count": 177,
  "sample": [
    "https://www.inews.id/news/sitemap.xml",
    "https://www.inews.id/news/nasional/sitemap.xml",
    "https://www.inews.id/news/internasional/sitemap.xml"
  ]
}

=== LIVE STREAMING (iNews) ===
{
  "channel": "inews",
  "url": "https://www.inews.id/streaming/",
  "embedUrl": "https://embed.rctiplus.com/live/inews/inewsid",
  "note": "Signed HLS behind embed is geo/IP-gated from non-ID egress"
}
```

---

## Disclaimer

For educational and research purposes only. All news content and trademarks belong to iNews / MNC Media.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
