# RideClaw CLI

[中文文档](README.zh-CN.md)

RideClaw CLI is the public command line tool for RideClaw Open API. It uses Bearer Token authentication, so API calls only need an `Authorization: Bearer ...` header.

## Features

- Bearer Token auth, no HMAC signing code in the public CLI.
- Ready-to-run binaries for Linux, macOS, and Windows.
- Output formats: table, JSON, and YAML.
- Commands for flight, hotel, bus, and order workflows.

## Install

### Linux / macOS

```bash
curl -L https://github.com/RideClawAI/rideclawopen-cli/releases/latest/download/rideclaw-$(uname -s | tr '[:upper:]' '[:lower:]')-amd64 -o rideclaw
chmod +x rideclaw
sudo mv rideclaw /usr/local/bin/
```

### Windows

Download `rideclaw-windows-amd64.exe` from the latest GitHub release.

## Quick Start

Create an access token in the RideClaw Open Platform console:

https://open.longxiachuxing.com/console

Save the token locally:

```bash
rideclaw login --token rdak_test_xxxxx
```

Search flights:

```bash
rideclaw flight search --from PEK --to SHA --date 2026-07-01
```

Search hotels:

```bash
rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25
```

Return JSON or YAML:

```bash
rideclaw flight search --from PEK --to SHA --date 2026-07-01 -o json
rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25 -o yaml
```

## Configuration

`rideclaw login` stores config at `~/.rideclaw/config.yaml`.

Environment variables override file config:

- `RIDECLAW_BASE_URL`
- `RIDECLAW_TOKEN`

## Development

```bash
go mod download
npm install
make test
make build
make docs
make build-all
```

## Documentation

- [User Guide](docs/USER_GUIDE.md)
- [API Reference](docs/API_REFERENCE.md)

## License

MIT
