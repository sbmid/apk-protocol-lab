# CNN Indonesia (Go Client)

A zero-dependency Go client for **CNN Indonesia** (`https://www.cnnindonesia.com/`) public RSS feeds and sitemap index.

- **Base URL:** https://www.cnnindonesia.com/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/b392457aff61476ce666a3fc71e2fa80

---

## Features

- **RSS & Channel Feeds** — Latest articles via `/rss` or `/<channel>/rss`.
- **Sitemap Index** — Lists all child sitemaps via `/sitemap.xml`.
- **Channels Constant** — `cnn.Channels` (nasional, internasional, ekonomi, olahraga, teknologi, hiburan, gaya-hidup, tv, edukasi, otomotif).
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd cnnindonesia-go
go run .
```

Or pass a channel slug:

```bash
go run . nasional
```

---

## Example Output Log

```json
=== RSS FEED ===
{
  "url": "https://www.cnnindonesia.com/rss",
  "total": 100,
  "sample": [
    {
      "title": "Ekspor Udang RI Rp28,18 T per Oktober 2026",
      "url": "https://www.cnnindonesia.com/ekonomi/20261225070601-92-1442790/ekspor-udang-ri-rp2818-t-per-oktober-2026",
      "publishedAt": "Fri, 25 Dec 2026 08:10:16 +0700"
    }
  ]
}

=== SITEMAP ===
{
  "total": 27,
  "sample": [
    { "url": "https://www.cnnindonesia.com/nasional/sitemap_news.xml", "lastmod": "2026-12-25T08:09:43+07:00" },
    { "url": "https://www.cnnindonesia.com/nasional/sitemap_web.xml", "lastmod": "2026-12-25T08:09:43+07:00" },
    { "url": "https://www.cnnindonesia.com/nasional/sitemap_video.xml", "lastmod": "2026-12-25T08:09:43+07:00" }
  ]
}
```

---

## Disclaimer

For educational and research purposes only. All news content and trademarks belong to CNN Indonesia / Transmedia.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
