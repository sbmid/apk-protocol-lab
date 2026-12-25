# Google Finance (Go Client)

A zero-dependency Go client for **Google Finance** (`https://www.google.com/finance`) quote URLs, search suggestions, and finance news search via Google News RSS.

- **Base URL:** https://www.google.com/finance
- **Reference Gist:** https://gist.github.com/ayashiiiyo/b94a860f84c367361023a44ce5fcc9cf

---

## Features

- **Quote URL Builder** — `gfinance.QuoteURL("BBCA", "IDX")`.
- **Search Suggestions** — `gfinance.SearchSuggestions(query)`.
- **News Search** — `gfinance.News(query, limit)` via Google News RSS.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd google-finance-go
go run . "AAPL stock"
```

---

## Example Output Log

```json
=== QUOTE URL ===
{
  "AAPL:NASDAQ": "https://www.google.com/finance/quote/AAPL:NASDAQ",
  "BBCA:IDX": "https://www.google.com/finance/quote/BBCA:IDX"
}

=== SEARCH SUGGESTIONS ===
{
  "query": "AAPL stock",
  "suggestions": ["aapl stock", "aapl stock price", "aapl stock chart", "aapl stock target price"]
}

=== NEWS SEARCH ===
{
  "query": "AAPL stock",
  "total": 3,
  "items": [
    {
      "title": "What's Going On With Apple Stock Thursday? - Benzinga",
      "publishedAt": "Thu, 24 Dec 2026 12:35:05 GMT",
      "source": "Benzinga"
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
