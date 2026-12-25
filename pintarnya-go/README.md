# Pintarnya (Go Client)

A zero-dependency Go client for **Pintarnya** (`com.pintarnyakerja`, `https://api.pintarnya.com/`) anonymous job listings API.

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.pintarnyakerja
- **Reference Gist:** https://gist.github.com/ayashiiiyo/da34a6ff2099c6431c091a8e52e245fd

---

## Features

- **Search Jobs & Filters** — `pintarnya.SearchJobs(query, page, pageSize, extra)`.
- **Similar Jobs & Employer Jobs** — `pintarnya.SimilarJobs(jobID)`, `pintarnya.EmployerJobs(employerID, page, pageSize)`.
- **Job Filters & Categories** — `pintarnya.Filters()`, `pintarnya.Categories()`.
- **Locations** — `pintarnya.Locations(page, pageSize)`.
- **Search Suggestions & Home Sections** — `pintarnya.SearchSuggestions()`, `pintarnya.Merchandising()`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd pintarnya-go
go run . kurir
```

---

## Example Output Log

```json
=== SEARCH JOBS: kurir ===
{
  "pagination": {
    "page": 1,
    "page_size": 3,
    "total_data": 3808,
    "total_page": 1270
  },
  "sample": [
    {
      "city": "Kota Adm. Jakarta Pusat",
      "employer": "INDOPSIKO EKSPRES LOGISTIK",
      "id": 1201783,
      "title": "Kurir Paket Motor - GTL/Sicepat/Astro/ID Express - Jakarta Pusat"
    },
    {
      "city": "Kota Adm. Jakarta Pusat",
      "employer": "Myrobin",
      "id": 1180200,
      "title": "Kurir Motor Shopee Express Jakarta Gambir 6 Hub (Cideng)"
    }
  ]
}

=== CATEGORIES ===
{
  "total": 12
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
