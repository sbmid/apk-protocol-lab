# apk-protocol-lab

A Go-only monorepo containing lightweight, zero-dependency protocol clients and reverse-engineered API implementations derived from Android APK network analysis.

Every project in this repository is built exclusively with the **Go standard library** — no third-party dependencies, no heavy runtimes, and single-binary compilation out of the box.

---

## Repository Structure

```text
apk-protocol-lab/
├── .gitignore
├── README.md
└── sea-war-uboat-raid-go/
    ├── go.mod
    ├── main.go
    ├── README.md
    └── seawar/
        ├── client.go
        ├── codec.go
        ├── pike.go
        └── types.go
└── free-fire-go/
    ├── go.mod
    ├── main.go
    ├── README.md
    └── ff/
        ├── client.go
        ├── crypto.go
        ├── proto.go
        └── types.go
```

---

## Projects

| Project | Package ID | Go Version | Dependencies | Status | Directory |
| --- | --- | --- | --- | --- | --- |
| **Sea War: Uboat Raid** | `com.bw.ud.googleplay` | `>= 1.21` (tested on `1.26.0`) | Zero (stdlib only) | Live Verified | [`sea-war-uboat-raid-go`](./sea-war-uboat-raid-go) |
| **Free Fire** | `com.dts.freefireth` | `>= 1.21` (tested on `1.26.0`) | Zero (stdlib only) | Live Verified | [`free-fire-go`](./free-fire-go) |

---

## Prerequisites

- **Go >= 1.21** installed and available in your `PATH`.
- Internet access for live protocol requests.

Verify your Go installation:

```bash
go version
```

---

## Quick Start

Clone the repository and run any project directly from its directory:

```bash
git clone https://github.com/<your-username>/apk-protocol-lab.git
cd apk-protocol-lab/sea-war-uboat-raid-go
go run . Abel
```

Or compile to a standalone binary:

```bash
go build -o seawar .
./seawar Abel
```

---

## Engineering Conventions

- **Go Only**: Every subproject is written strictly in Go.
- **Zero External Dependencies**: Rely on Go's standard library (`net`, `net/http`, `encoding/binary`, `encoding/json`, `crypto/rand`, etc.) whenever possible.
- **Self-Contained Modules**: Each subdirectory maintains its own `go.mod` and a complete English `README.md`.
- **Clean Repository**: Compiled binaries (`*.exe`), APK files (`*.apk`, `*.xapk`), logs, and `.env` files are excluded via `.gitignore`.

---

## Disclaimer

This repository is intended strictly for educational, research, and interoperability purposes. All application names, trademarks, assets, and backend services belong to their respective owners. Do not use these tools to violate any service's Terms of Service.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
