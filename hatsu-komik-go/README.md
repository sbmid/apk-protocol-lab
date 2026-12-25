# Hatsu Komik (Go Client)

A zero-dependency Go client for **Hatsu Komik** (`https://new.hatsu.to/`) using its public same-origin JSON API (`/api/public/*` and `/api/user/genres`). No login, captcha, or signing required.

- **Base URL:** https://new.hatsu.to/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/c7ec265ed7ce4d4cb93fc8373e3f7406

---

## Features

- **Home Sections** — Featured, New Releases, Updated, Project, and Popular Genres via `Home()` / individual helpers.
- **Genres** — Full genre list with counts via `Genres()`.
- **Quick Search & Search** — Fast search (`QuickSearch`) and paginated title search (`Search`).
- **Catalog & Filters** — Filter by `genre` (slug/name/id), `author`, `artist`, `type` (`MANGA`/`MANHWA`/`MANHUA`), `status` (`ONGOING`/`COMPLETED`), `yearFrom`/`yearTo`, and `sortBy`/`sort`.
- **Browse by Genre** — Paginated genre browsing via `ByGenre`.
- **Comic Detail & Chapter List** — Full metadata, synopsis, genres, authors, artists, score, views, `isAdult` label, and chapter list.
- **Chapter Page Images & Navigation** — Sorted CDN image URLs with `prevChapter`/`nextChapter` links.
- **Zero External Dependencies** — Built strictly with the Go standard library.

> Note: Bookmarks, reading history, notifications, comments/reviews, and chat require an account. Premium/join is paid.

---

## Quick Start

```bash
cd hatsu-komik-go
go run . "blue lock"
```

---

## Example Output Log

```json
=== HOME SUMMARY ===
{
  "featured": 12,
  "new": 12,
  "project": 573,
  "totalGenres": 167,
  "updated": 12
}

=== SEARCH: blue lock ===
{
  "total": 3,
  "sample": [
    {
      "slug": "blue-lock-episode-nagi",
      "title": "Blue Lock: Episode Nagi",
      "type": "MANGA",
      "score": 8.3,
      "chaptersCount": 25
    },
    {
      "slug": "blue-lock",
      "title": "Blue Lock",
      "type": "MANGA",
      "score": 7.4,
      "chaptersCount": 384
    }
  ]
}

=== DETAIL: blue-lock-episode-nagi ===
{
  "chaptersCount": 25,
  "isAdult": false,
  "score": 8.3,
  "status": "ONGOING",
  "title": "Blue Lock: Episode Nagi",
  "type": "MANGA"
}

=== CHAPTER 25 ===
{
  "nextChapter": null,
  "prevChapter": {
    "id": "01a10ce3-d475-709f-bde6-ed07afccacf3",
    "number": 24,
    "slug": "blue-lock-episode-nagi-chapter-24"
  },
  "samplePages": [
    {
      "page": 1,
      "image": "https://cdn.hatsu.id/hts/hatsu_B/B/blue-lock-episode-nagi/25/1.png"
    },
    {
      "page": 2,
      "image": "https://cdn.hatsu.id/hts/hatsu_B/B/blue-lock-episode-nagi/25/2.png"
    }
  ],
  "totalPages": 34
}
```

---

## Disclaimer

For educational and research purposes only. All comic content and trademarks belong to their respective owners.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
