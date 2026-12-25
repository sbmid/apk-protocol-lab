# SEOmator (Go Client)

A zero-dependency Go client for **SEOmator** (`https://seomator.com/`) free guest SEO tools (`POST /api/tools/<tool>`).

- **Base URL:** https://seomator.com/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/4708f9e7b3d58ffae7f91b2a6af349ed

---

## Features

- **Tools Catalog** — `seomator.Tools()` (25 tools listed).
- **Authority & Backlinks** — `DomainAuthority`, `PageAuthority`, `BacklinkSummary`.
- **Keywords & Traffic** — `KeywordSuggestions`, `KeywordCompetition`, `RankedKeywords`, `OrganicTraffic`.
- **SERP & AI Search** — `GoogleSERP`, `BingSERP`, `YouTubeSERP`, `GoogleAIOverview`, `GoogleAIMode`, `AIBrandVisibility`.
- **Technical SEO** — `MetaTags`, `RedirectChain`, `HTTPHeaders`, `InternalLinks`, `KeywordDensity`, `MobileSupport`, `RobotsTxt`, `SitemapFinder`, `Crawlability`, `FetchAsGoogle`.
- **Generators** — `SchemaGenerate`, `SlugGenerator` (local).
- **Zero External Dependencies** — Built strictly with the Go standard library.

> Note: Guest tools enforce per-tool daily limits (returns `DAILY_LIMIT` on HTTP `429`).

---

## Quick Start

```bash
cd seomator-go
go run . https://example.com
```

---

## Example Output Log

```text
=== SLUG GENERATOR ===
{
  "input": "Cara Membuat Website!",
  "slug": "cara-membuat-website"
}
[main.go -> MetaTags] error: HTTP 404 on meta-tags
```

*(Note: `SlugGenerator` runs locally. `POST https://seomator.com/api/tools/meta-tags` returned HTTP 404 during live testing.)*

---

## Disclaimer

For educational and research purposes only.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
