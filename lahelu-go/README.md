# Lahelu (Go Client)

A zero-dependency Go client for **Lahelu** (`com.lahelu`, v2.0.0) anonymous REST API (`https://lahelu.com/api/*`).

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.lahelu
- **Reference Gist:** https://gist.github.com/ayashiiiyo/58daaa62b68f239df590f8e1b4eeca04

---

## Features

- **Search Meme, Hashtag Posts, Topic Posts, User Posts** — Cursor-paginated.
- **Search User & Stalk Account** — Public profile stats & avatar.
- **Topics & Search Topic** — Community listing and search.
- **Comments & Replies** — By `postId` and `commentId`.
- **Trending Categories / Constants** — `lahelu.Constants()`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd lahelu-go
go run . bapak
```

---

## Example Output Log

```json
=== STALK: bapak ===
{
  "avatar": "https://cache.lahelu.com/avatar-UIZsxNodr-1685195358189",
  "totalPosts": 23,
  "totalUpvotes": 377,
  "userId": "UIZsxNodr",
  "username": "bapak"
}

=== SEARCH MEME: kucing ===
{
  "count": 6,
  "sample": [
    {
      "postId": "PX6FPH0bb",
      "title": "Kucing",
      "totalUpvotes": 3
    },
    {
      "postId": "PKYCAxQbV",
      "title": "Kenapa kucing ini histeris",
      "totalUpvotes": 2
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
