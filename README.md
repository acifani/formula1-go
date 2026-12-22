# formula1-go

`f1go` is a command line application to show and display Formula1 schedules, standings, and results.

<img width="980" alt="" src="./demo.gif">

## Features

- WCC standings
- WDC standings
- Season schedule
- Race results
- Qualifying results
- Driver results

## Install

This branch is written in [Blood](https://github.com/anomalyco/blood), a pre-alpha language. There are
no prebuilt binaries for it, so build it from source on Linux or macOS. You need Blood 0.0.19 and
Clang 16 or newer.

```shell
make f1go
./f1go
```

Blood's TLS code has not been security-audited. `f1go` only uses it to download public race data.

The released version, which also runs on Windows, is written in Go and lives on the `main` branch.

## Development

```shell
make test
make check
```

## Usage

**formula1-go** can be launched by running the `f1go` command in your terminal.

By default, it will show the latest race results. You can then navigate the application:

- `s` - Season schedule
- `d` - WDC standings
- `c` - WCC standings

When viewing the season schedule or a specific race, you can type `q` to view the qualifying results.
