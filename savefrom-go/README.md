# SaveFrom (Go Client)

A zero-dependency Go client for **SaveFrom** (`https://savefrom.co.id/`) with HMAC-SHA256 v2 request signing.

- **Base URL:** https://savefrom.co.id
- **Reference Gist:** https://gist.github.com/ayashiiiyo/ed04dee854477304b583a65760202ead

---

## Features

- **HMAC-SHA256 Request Signing (v2)** — `savefrom.SignMessage(url, ts)`.
- **Convert URL to Download Links** — `savefrom.Convert(url)` against `https://api-wh.savefrom.co.id/api/convert`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

---

## Quick Start

```bash
cd savefrom-go
go run . "https://www.youtube.com/watch?v=jNQXAC9IVRw"
```

---

## Example Output Log

```json
{
  "code": "window.parent.sf.result.showEmptyResult({\"html\":\"Something went wrong. Please try to reload the page or use another browser.\",\"invalid_request\":true,\"resource\":\"\",\"success\":false,\"source_url\":\"https://www.youtube.com/watch?v=jNQXAC9IVRw\"},false,true,false);",
  "info": -1
}
```

*(Note: `api-wh.savefrom.co.id/api/convert` responds cleanly with JSON; check clock offset / signature format if `invalid_request: true` is returned.)*

---

## Disclaimer

For educational and research purposes only.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
