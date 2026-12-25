# Weathernews (Go Client)

A zero-dependency Go client for **Weathernews** (`wni.WeathernewsTouch.jp`, v7.5.4) anonymous public endpoints.

- **Google Play Store:** https://play.google.com/store/apps/details?id=wni.WeathernewsTouch.jp
- **Reference Gist:** https://gist.github.com/ayashiiiyo/320c48865e10f45faa5333b95cce95f1

---

## Features

- **News Topics** — `weathernews.NewsTopics()` (`/app/json/topics/picup.json`).
- **Tab Menu & Channels** — `weathernews.TabMenu()`.
- **Live Camera Detail** — `weathernews.LivecamDetail(cameraID)`.
- **Regional Forecast Video URL** — `weathernews.RegionalVideoURL(region)` (hokkaido, tohoku, kanto, chubu, kinki, chugoku, kyusyu).
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd weathernews-go
go run .
```

---

## Example Output Log

```json
=== NEWS TOPICS ===
{
  "count": 4,
  "sample": [
    {
      "ch": "web",
      "edit_tm": 1798158000,
      "title": "北日本の太平洋側は大雪に　平野部でも積雪増加に注意",
      "url": "https://weathernews.jp/news/202612/250071/?fm=app_topics1"
    }
  ]
}

=== REGIONAL VIDEO URL ===
{
  "kanto": "https://mwsgvs.weathernews.jp/jpmobile/update/kanto.mp4"
}
```

---

## Disclaimer

For educational and research purposes only. All weather data and trademarks belong to Weathernews Inc.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
