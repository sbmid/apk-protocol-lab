# Kompas (Go Client)

A zero-dependency Go client for **Kompas.com** (`https://www.kompas.com/`) public endpoints.

- **Base URL:** https://www.kompas.com/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/1446050c594cf9f2712c34576b283158

---

## Features

- **Sitemap** — Lists all Kompas child sitemaps via `kompas.Sitemap()`.
- **Most Commented** — Public JSON endpoint `apiscomment.kompas.com/most-commented`.
- **Jadwal Sholat** — Daily & full monthly prayer schedule by city.
- **Channels Constant** — `kompas.Channels` (nasional, money, tekno, bola, lifestyle, etc.).
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd kompas-go
go run . jakarta
```

---

## Example Output Log

```json
=== SITEMAP ===
{
  "total": 51,
  "sample": [
    "https://www.kompas.com/sitemap-basic.xml",
    "https://www.kompas.com/sitemap-news-tren.xml",
    "https://www.kompas.com/sitemap-news-edu.xml"
  ]
}

=== MOST COMMENTED ===
{
  "total": 10,
  "sample": [
    {
      "title": "Prabowo: Di Kabinet Banyak Orangnya Jokowi, Saya Enggak Peduli",
      "comments": 22,
      "channelLabel": "NEWS"
    }
  ]
}

=== JADWAL SHOLAT: jakarta ===
{
  "monthlyCount": 31,
  "today": {
    "subuh": "04:15",
    "terbit": "05:35",
    "dzuhur": "11:56",
    "ashar": "15:22",
    "maghrib": "18:10",
    "isya": "19:26"
  },
  "url": "https://www.kompas.com/jadwal-sholat/kota-jakarta"
}
```

---

## Disclaimer

For educational and research purposes only. All content and trademarks belong to Kompas.com.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
