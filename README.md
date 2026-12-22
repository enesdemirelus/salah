# salah

Prayer times in your terminal.

```
╭───────────────────────────────╮
│            Chicago            │
│  21 Dec 2026 · 12 Rajab 1448  │
├───────────────────────────────┤
│        Fajr      05:51        │
│        Dhuhr     11:49        │
│      ▸ Asr       14:05        │
│        Maghrib   16:23        │
│        Isha      17:47        │
├───────────────────────────────┤
│     Maghrib in 1h 12m 45s     │
╰───────────────────────────────╯
```

## Install

Requires [Go](https://go.dev/dl/) 1.26.8 or newer.

```sh
git clone https://github.com/enesdemirelus/salah.git
cd salah
go install .
```

If `salah` is not found, add `$(go env GOPATH)/bin` to your `PATH`.

## Usage

```sh
salah
salah -location "san jose, ca"
salah -setup
```

- `salah` detects your location from your IP address, which can be off by a few towns.
- `-location` uses the city you give it.
- `-setup` lets you choose the calculation method and jurisprudence again. It also runs the first time.

Prayer times come from [Aladhan](https://aladhan.com/prayer-times-api) and IP location from [ipinfo.io](https://ipinfo.io).
