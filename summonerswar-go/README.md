# Summoners War (Go Client)

A zero-dependency Go client for the **Summoners War** (`com.com2us.smon.normal.freefull.google.kr.android.common`, v9.4.3) encrypted gateway protocol.

- **Google Play Store:** https://play.google.com/store/apps/details?id=com.com2us.smon.normal.freefull.google.kr.android.common
- **Reference Gist:** https://gist.github.com/ayashiiiyo/ab2e57bb584660d411f7d01f5e379e77

---

## Features

- **Gateway Encrypt & Decrypt** — AES-128-CBC (PKCS#7) + zlib inflate using Go stdlib.
- **Server Discovery & Region URLs** — `sw.GetLocations()` across all 6 regions (Global, Korea, Japan, China, SEA, Europe).
- **Game Version Info** — `sw.GetVersionInfo(versionURL)`.
- **Server Status** — `sw.GetServerStatus(statusURL)`.
- **Generic Gateway RPC** — `sw.GatewayRequest(gatewayURL, command, params)`.
- **Zero External Dependencies** — Built strictly with the Go standard library.

> **Note:** `GuestLogin` / `HubUserLogin`, `Stalk`, `WizardInfo`, `LobbyInfo`, and `RTA Replay` require a valid Hive session.

---

## Quick Start

```bash
cd summonerswar-go
go run .
```

---

## Example Output Log

```json
=== SERVER DISCOVERY (LOCATIONS) ===
{
  "country_code": "ID",
  "tvalue": 1798162131,
  "servers": [
    { "server_id": 2, "gateway": "https://summonerswar-kr-lb.qpyou.cn/api/gateway_c2.php" },
    { "server_id": 3, "gateway": "https://summonerswar-jp-lb.qpyou.cn/api/gateway_c2.php" },
    { "server_id": 1, "gateway": "https://summonerswar-gb-lb.qpyou.cn/api/gateway_c2.php" },
    { "server_id": 5, "gateway": "https://summonerswar-sea-lb.qpyou.cn/api/gateway_c2.php" },
    { "server_id": 6, "gateway": "https://summonerswar-eu-lb.qpyou.cn/api/gateway_c2.php" }
  ]
}

=== VERSION INFO ===
{
  "version_data": [
    { "name": "protocol", "version": "13400" },
    { "name": "infocsv", "version": "4.08.64_Bs2K3n6M" }
  ]
}

=== SERVER STATUS ===
{
  "maintenance": 0
}
```

---

## Disclaimer

For educational and research purposes only. All game names and trademarks belong to Com2uS.

---

## Author

- **Azrial Galih Prasetyo**
- Instagram: `@al.sebirumatahari_`
- Telegram: `@sbmshop`
