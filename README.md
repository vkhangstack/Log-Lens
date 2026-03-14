# loglens

CLI analytics tool for parsing, filtering, and analyzing structured JSON logs.

## Download

Pre-built binaries are available on the [Releases page](https://github.com/vkhangstack/loglens/-/releases).

| Platform              | File                        |
| --------------------- | --------------------------- |
| macOS (Apple Silicon) | `loglens-darwin-arm64`      |
| macOS (Intel)         | `loglens-darwin-amd64`      |
| Linux (x86_64)        | `loglens-linux-amd64`       |
| Linux (ARM64)         | `loglens-linux-arm64`       |
| Windows (x86_64)      | `loglens-windows-amd64.exe` |

Download, make executable, and run:

```bash
chmod +x loglens-darwin-arm64
./loglens-darwin-arm64 --help
```

---

## Install

**Build from source (requires Go 1.21+):**

```bash
# Current platform → dist/
./scripts/build.sh

# All platforms
./scripts/build.sh --all

# Specific target
./scripts/build.sh --platform linux/amd64
```

**Install to PATH:**

```bash
go install .
```

---

## Log Format

Expects newline-delimited JSON (NDJSON). Each line:

```json
{
  "timestamp": "2026-03-03T17:00:17.527Z",
  "severity": "DEBUG",
  "service.name": "kbm_chocolat_service",
  "service.version": "0.0.1",
  "deployment.environment": "development",
  "host.name": "Khangs-Mac-mini.local",
  "process.pid": 41362,
  "request.id": "{\"code\":\"200\",\"data\":{...},\"message\":\"Request successful!\",\"requestId\":\"...\",\"requestTime\":\"36 ms\"}",
  "log.message": "BaseController execute func responseSuccess:"
}
```

The `request.id` field is a nested JSON string — it is automatically parsed to expose HTTP status code, response time, and payload data.

---

## Commands

### `view` — Pretty-print log entries

```bash
loglens view <file>
loglens view <file> [flags]
cat app.log | loglens view
```

**Flags:**

| Flag             | Short | Description                                                   |
| ---------------- | ----- | ------------------------------------------------------------- |
| `--severity`     | `-s`  | Filter by severity: `DEBUG`, `INFO`, `WARN`, `ERROR`, `FATAL` |
| `--service`      | `-S`  | Partial match on service name                                 |
| `--env`          | `-e`  | Exact match on deployment environment                         |
| `--search`       | `-q`  | Substring search in `log.message`                             |
| `--code`         | `-c`  | Filter by HTTP status code (`200`, `500`, etc.)               |
| `--from`         |       | Show entries from this time (RFC3339 or `2006-01-02`)         |
| `--to`           |       | Show entries up to this time                                  |
| `--compact`      |       | One-line output per entry                                     |
| `--limit` / `-n` |       | Max number of entries to display                              |

**Examples:**

```bash
# All entries, full format
loglens view app.log

# Only errors
loglens view app.log --severity ERROR

# 5xx responses, compact
loglens view app.log --code 500 --compact

# Production errors in a time range
loglens view app.log --env production --severity ERROR \
  --from 2026-03-03T17:00:00Z --to 2026-03-03T18:00:00Z

# Search log messages
loglens view app.log --search "responseSuccess"

# Last 20 entries
loglens view app.log --limit 20
```

---

### `stats` — Aggregated statistics

```bash
loglens stats <file>
cat app.log | loglens stats
```

Outputs: total entries, time range, breakdown by severity / service / status code / environment, and request timing (avg / min / max).

**Flags:** same as `view` minus `--compact` and `--limit`.

**Examples:**

```bash
# Full stats
loglens stats app.log

# Stats for production only
loglens stats app.log --env production

# Stats for errors today
loglens stats app.log --severity ERROR --from 2026-03-04
```

---

### `follow` — Real-time log tail

```bash
loglens follow <file>
```

Streams new entries appended to the file (equivalent to `tail -f`). Supports the same filters as `view`.

**Flags:**

| Flag         | Short | Description                                    |
| ------------ | ----- | ---------------------------------------------- |
| `--severity` | `-s`  | Filter by severity                             |
| `--service`  | `-S`  | Filter by service name                         |
| `--code`     | `-c`  | Filter by HTTP status code                     |
| `--search`   | `-q`  | Substring search in message                    |
| `--compact`  |       | One-line output                                |
| `--poll`     |       | Poll interval in milliseconds (default: `250`) |

**Examples:**

```bash
# Follow all new entries
loglens follow app.log

# Follow only errors, compact
loglens follow app.log --severity ERROR --compact

# Follow with faster polling
loglens follow app.log --poll 100
```

---

## Output Samples

**Full format (`view`):**

```
2026-03-03 17:00:17.527  DEBUG  kbm_chocolat_service@0.0.1 [development]
  msg: BaseController execute func responseSuccess:
  status: HTTP 200  time: 36 ms  reqId: 019cb4a4-aedf-7aae-ae37-973dbc89c585
  resp: Request successful!
  data:
    {
      "name": "Vui vủie hông quạo",
      "status": "active"
    }
  host: Khangs-Mac-mini.local  pid: 41362
────────────────────────────────────────────────────────────────────────
```

**Compact format (`--compact`):**

```
17:00:17 DEBUG  BaseController execute func responseSuccess: [200 36 ms]
17:01:05 ERROR  BaseController execute func responseError:   [500 120 ms]
```

**Stats:**

```
════════════════════════════════════════════════════
  KBM Chocolat Service — Log Statistics
════════════════════════════════════════════════════
  Total entries: 4
  Time range:    2026-03-03 17:00:17 → 2026-03-03 17:03:10

  By severity:
    DEBUG      1 ██████
    INFO       1 ██████
    WARN       1 ██████
    ERROR      1 ██████

  By status code:
    200        2
    404        1
    500        1

  Request timing:
    avg 45ms   min 8ms   max 120ms
════════════════════════════════════════════════════
```

---

### `trace` — Deep analysis by requestId or userId

```bash
loglens trace <file> --request-id <id>
loglens trace <file> --user-id <id>
```

Collects all log entries matching the given requestId or userId and renders a chronological timeline with request details, data payload, and an aggregated summary. One of `--request-id` or `--user-id` is required.

**Flags:**

| Flag           | Short | Description                                              |
| -------------- | ----- | -------------------------------------------------------- |
| `--request-id` | `-r`  | Trace by exact `requestId` (inside `request.id` payload) |
| `--user-id`    | `-u`  | Trace by `userId` extracted from `data` payload          |
| `--compact`    |       | One-line timeline entries                                |

**Supported `userId` keys** (auto-detected in `data`):
`userId`, `user_id`, `uid`, `accountId`, `account_id`, `memberId`, `member_id`

**Examples:**

```bash
# Trace a single request end-to-end
loglens trace app.log --request-id 019cb4a4-aedf-7aae-ae37-973dbc89c585

# Trace all activity for a user (full session)
loglens trace app.log --user-id user-abc-123

# Compact timeline for a user session
loglens trace app.log --user-id user-abc-123 --compact
```

**Output includes:**

- Chronological timeline: timestamp, severity, HTTP status, response time, data payload
- Summary: total entries, session span, status code breakdown, severities, request timing (avg/min/max)

**Sample output:**

```
══════════════════════════════════════════════════════════════════════
  USER SESSION TRACE  user-abc-123
  Found: 3 entries
══════════════════════════════════════════════════════════════════════

  Timeline

  [01] 17:02:44.300 INFO   BaseController execute func responseSuccess:
       → HTTP 200  15 ms (OK)
  [02] 17:04:22.500 DEBUG  BaseController execute func responseSuccess:
       → HTTP 200  42 ms (Request successful!)
  [03] 17:05:11.900 ERROR  BaseController execute func responseError:
       → HTTP 500  3001 ms (Payment gateway timeout)

  Summary
  Total entries:     3
  Session span:      2m27.6s
  Status codes:      200×2  500×1
  Request time:      avg 1.019s  min 15ms  max 3.001s
══════════════════════════════════════════════════════════════════════
```

---

## Project Structure

```
.
├── main.go
├── cmd/
│   ├── root.go       # CLI root command
│   ├── view.go       # view subcommand
│   ├── stats.go      # stats subcommand
│   ├── follow.go     # follow subcommand
│   └── trace.go      # trace subcommand (requestId / userId deep analysis)
├── internal/
│   ├── parser/
│   │   └── log_entry.go    # JSON + nested request.id parsing
│   ├── filter/
│   │   └── filter.go       # multi-criteria filtering
│   └── display/
│       ├── pretty_print.go  # colored output rendering
│       └── stats.go         # stats aggregation + display
├── scripts/
│   └── build.sh      # cross-platform build script
└── testdata/
    └── sample.log    # sample log entries for testing
```
