# Mindgrasp (Go Client)

A zero-dependency Go client for **Mindgrasp** (`https://www.mindgrasp.ai/`) public guest tools. No login, captcha, or request signing required.

- **Base URL:** https://www.mindgrasp.ai/
- **Reference Gist:** https://gist.github.com/ayashiiiyo/8b8092081ab60602c85c8046fe69af3b

---

## Features

- **Tools Catalog** — 17 entries (15 live, 2 marked `NOT_LIVE`).
- **AI Summarizer** — Text, Article URL, and YouTube URL.
- **AI Transcriber** — YouTube URL.
- **AI Notes** — Structured study notes.
- **AI Flashcard Maker** — Q&A flashcard decks.
- **AI Quiz Maker** — Multiple-choice & true/false quizzes with explanations.
- **Paraphraser**, **Grammar Checker**, **Plagiarism Checker (Originality Review)**
- **Homework Helper**, **Math Solver**, **Question Generator**, **Practice Test**
- **Essay Writer**, **Thesis Generator**, **Academic Writer**
- **Zero External Dependencies** — Built strictly with the Go standard library.

> **Quota & Limitations:**
> - Guest quota is **2x per tool per 24 hours** (returns `QUOTA` / `RATE_LIMIT` on HTTP `429`).
> - `studySession` (app.mindgrasp.ai) and `pdfReader` chat are marked **NOT_LIVE**.

---

## Quick Start

```bash
cd mindgrasp-go
go run .
```

---

## Example Output Log

```json
=== TOOLS CATALOG ===
{
  "live": 15,
  "total": 17,
  "tools": [
    { "name": "summarize", "path": "/ai-summarizer/text", "live": true },
    { "name": "transcribeYoutube", "path": "/ai-transcriber", "live": true },
    { "name": "notes", "path": "/note-taking/smart-notes", "live": true },
    { "name": "flashcards", "path": "/flashcard-maker", "live": true },
    { "name": "quiz", "path": "/quiz-maker", "live": true }
  ]
}

=== MATH SOLVER ===
{
  "content": "## Problem Type\n**Polynomial differentiation**\n\n## Answer\n\\[\n\\boxed{3x^2+2}\n\\]"
}
```

---

## Disclaimer

For educational and research purposes only. All trademarks and AI services belong to Mindgrasp.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
