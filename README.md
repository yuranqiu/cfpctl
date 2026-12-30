# cfpctl

[English](README.md) · [简体中文](README.zh-CN.md)

Filter conferences by CCF rank and research area, inspect submission times, track venues and export a calendar. Run `cfpctl` without arguments to open the interactive browser.

## Installation

Choose the archive for your OS and CPU in [GitHub Releases](https://github.com/yuranqiu/cfpctl/releases/latest). Compare its SHA256 with `checksums.txt` from the same release. On Windows, extract the ZIP and run `.\cfpctl.exe version`. On macOS or Linux, unpack the tar.gz file and run `./cfpctl version`. Add the executable directory to PATH to use the commands below.

To install from source, use Go 1.26.5 or later.

```sh
go install github.com/yuranqiu/cfpctl@latest
```

## Find and plan submissions

`show --year` selects the edition year and falls back to the submission year for unnamed editions. `upcoming --year` always selects the calendar year of the submission deadline. `show` includes UTC offsets. AoE means UTC−12.

```sh
cfpctl list --ccf A --field ai
cfpctl search cvpr
cfpctl show sigkdd --year 2027
cfpctl upcoming --within 90d --ccf A
cfpctl upcoming --year 2026
cfpctl timeline --within 6m
cfpctl plan --field ai --next 6m
cfpctl compare icml iclr neurips
cfpctl stats
cfpctl version
```

In the browser, press `/` to search, `Enter` for details, `Esc` to return, `j/k` or the arrow keys to scroll, `f` to filter by field, `s` to sort, `w` to toggle a watch, `Tab` for the watchlist and `q` to quit. CLI aliases include `s`, `up`, `tl`, `w` and `wl`. Run `cfpctl completion-help` for shell setup.

## Watchlist, calendar and reminders

```sh
cfpctl watch acl
cfpctl watchlist
cfpctl calendar export --remind 7d,24h -o deadlines.ics
cfpctl calendar export --all --ccf A -o ccf-a.ics
cfpctl unwatch acl
cfpctl remind set acl --before 7d,24h
cfpctl remind list
cfpctl remind check
cfpctl notify setup --help
cfpctl notify status
```

Calendar export defaults to watched venues. Use `--all`, `--ccf` or `--field` to select from the full dataset. Reminders are independent of the watchlist. Remove one with `cfpctl remind remove acl`. Intervals accept positive whole days, months (30 days) and years (365 days). Alarms also accept hours.

Configure Telegram or a JSON POST endpoint over HTTPS with `notify setup`. `notify test` sends a real message. `remind check` previews reminders within three days on either side of now. `remind check --send` sends reminders due in the last 24 hours. Run it once a day using your system scheduler. Repeated runs can resend messages. Notification credentials are stored in plain text in `cfpctl/notify.yaml` under the user configuration directory.

## Data and updates

The December 31, 2026 [embedded snapshot](https://github.com/yuranqiu/cfpctl-data/commit/4baa6333e4a2385275e3989035eaabd16aeaf607) covers 327 conferences in 10 categories, with 58 CCF A, 130 B and 139 C. There are 238 venues with acceptance rates, 12 with named tracks, 3 with rolling review and 12 carrying the maintainer’s `verified` flag. At midnight in Shanghai on that date, 45 venues had at least one future submission deadline, including secondary tracks. Check the relevant edition and track on the official site before submitting.

`update` downloads and validates a complete snapshot. Pass `--force` to refresh again within 24 hours. Commands prefer `cfpctl/data.zip` in the user configuration directory and fall back to the bundled data when the cache is missing or invalid. The first `diff` saves a baseline. Subsequent runs compare future submission and abstract deadlines, then update the baseline.

```sh
cfpctl diff
cfpctl update
cfpctl diff
cfpctl validate
cfpctl validate --data-dir ../cfpctl-data
```

`validate` checks the embedded files by default. Use `--data-dir` to check a local [data checkout](https://github.com/yuranqiu/cfpctl-data).

## Development and daily updates

Use the Go version in `go.mod` and Python 3.12 or 3.14 as in CI. Clone the data repository alongside this repository.

```sh
go vet ./...
go test ./...
go build
go run . validate --data-dir ../cfpctl-data
python -m pip install -r scripts/requirements.txt
python -m unittest discover -s scripts/tests
python scripts/update_official.py --data-dir ../cfpctl-data --report ../official.json --summary ../official.md --cache-dir ../pages
python scripts/audit_coverage.py --report ../official.json --ccf A
```

The official updater generates reports by default. Use `--slug` to select venues, `--offline` to replay saved pages and `--apply` to write supported changes that match a unique edition and track. An `ok` result describes a matched submission deadline in this run. Ambiguous rounds, missing time zones and new editions require review. Date-only decisions retain calendar precision. The `verified` flag is maintained separately.

The [daily workflow](https://github.com/yuranqiu/cfpctl/actions/workflows/daily-update.yml) is scheduled at 00:17 UTC (08:17 in Shanghai). Manual runs default to report-only mode. The job tests the updater, collects official evidence, validates YAML and proposes supported changes through the data repository’s `auto/official-update` PR. Maintainers review and merge the PR, then refresh the embedded files for release. Reports and page snapshots are retained for 30 days. Set the application repository’s `CFPCTL_DATA_TOKEN` Actions secret with read/write access to Contents and Pull requests on the data repository.

## License

MIT
