# 🎄 Advent of Code Solutions (Go)

## Usage

`task` is pinned as a [Go tool](https://go.dev/doc/modules/managing-dependencies#tool), so every command runs through `go tool task` from the repository root.

| Command                          | Description                                                                  |
| -------------------------------- | ---------------------------------------------------------------------------- |
| `go tool task setup -- 3`        | Scaffold day 3 (input download, templates) for the current year              |
| `go tool task setup -- 3 2024`   | Scaffold day 3 of 2024                                                       |
| `go tool task run -- test`       | Run today's day on the test input (`-- 1`, `-- 2` or nothing for both parts) |
| `go tool task run DAY=3 -- test` | Run day 3 on the test input                                                  |
| `go tool task fmt`               | Run `gofmt -s` on today's day                                                |
| `go tool task fmt DAY=3`         | Run `gofmt -s` on day 3                                                      |
| `go tool task fmt:all`           | Run `gofmt -s` on the whole repository                                       |
| `go tool task bench`             | Benchmark today's day (both parts, `-benchmem`)                              |
| `go tool task bench DAY=3`       | Benchmark day 3                                                              |

`DAY` and `YEAR` default to today (day and year of the current date) and can be overridden: `go tool task bench DAY=3 YEAR=2024`.

This repository contains my solutions for the annual **[Advent of Code](https://adventofcode.com/)** challenges.

## Benchmarks

### 2026

Benchmark results made on an Apple M4 processor (input parsing included).

| Day                  |  Part One  |  Part Two  |
| -------------------- | :--------: | :--------: |
| [Day 1](2026/day01)  | `31.99 μs` | `31.55 μs` |
| [Day 2](2026/day02)  | `5.58 μs`  | `3.50 μs`  |
| [Day 3](2026/day03)  |            |            |
| [Day 4](2026/day04)  |            |            |
| [Day 5](2026/day05)  |            |            |
| [Day 6](2026/day06)  |            |            |
| [Day 7](2026/day07)  |            |            |
| [Day 8](2026/day08)  |            |            |
| [Day 9](2026/day09)  |            |            |
| [Day 10](2026/day10) |            |            |
| [Day 11](2026/day11) |            |            |
| [Day 12](2026/day12) |            |            |

### 2025

Benchmark results made on an AMD Ryzen 7 7700X processor (input parsing included).

| Day                  |  Part One   |  Part Two   |
| -------------------- | :---------: | :---------: |
| [Day 1](2025/day01)  | `44.05 μs`  | `45.99 μs`  |
| [Day 2](2025/day02)  | `29.60 ms`  | `175.79 ms` |
| [Day 3](2025/day03)  | `46.72 μs`  | `81.14 μs`  |
| [Day 4](2025/day04)  | `271.78 μs` | `584.03 μs` |
| [Day 5](2025/day05)  | `51.11 μs`  | `27.68 μs`  |
| [Day 6](2025/day06)  | `43.25 μs`  | `261.86 μs` |
| [Day 7](2025/day07)  | `291.13 μs` | `48.77 μs`  |
| [Day 8](2025/day08)  | `72.35 ms`  | `69.72 ms`  |
| [Day 9](2025/day09)  | `192.88 μs` | `125.09 ms` |
| [Day 10](2025/day10) | `742.16 μs` | `723.92 ms` |
| [Day 11](2025/day11) | `91.42 μs`  | `390.32 μs` |
| [Day 12](2025/day12) | `227.37 ms` |   `0 ns`    |

### 2024

Benchmark results made on an AMD Ryzen 7 7700X processor (input parsing included).

| Day                  |  Part One   |   Part Two   |
| -------------------- | :---------: | :----------: |
| [Day 1](2024/day01)  | `111.36 μs` | `125.55 μs`  |
| [Day 2](2024/day02)  | `99.72 μs`  | `175.37 μs`  |
| [Day 3](2024/day03)  | `311.90 μs` | `712.42 μs`  |
| [Day 4](2024/day04)  | `133.60 μs` |  `43.70 μs`  |
| [Day 5](2024/day05)  | `338.46 μs` | `442.76 μs`  |
| [Day 6](2024/day06)  | `357.26 μs` | `1287.71 ms` |
| [Day 7](2024/day07)  | `851.45 μs` | `114.58 ms`  |
| [Day 8](2024/day08)  | `29.40 μs`  | `104.66 μs`  |
| [Day 9](2024/day09)  | `32.54 μs`  |  `97.58 ms`  |
| [Day 10](2024/day10) | `813.21 μs` |  `24.73 μs`  |
| [Day 11](2024/day11) | `262.61 μs` |  `10.05 ms`  |
| [Day 12](2024/day12) |  `3.39 ms`  |  `3.41 ms`   |
| [Day 13](2024/day13) | `94.73 μs`  |  `90.42 μs`  |
| [Day 14](2024/day14) | `321.05 μs` |  `93.05 ms`  |
| [Day 15](2024/day15) | `229.24 μs` | `279.55 μs`  |
| [Day 16](2024/day16) |  `9.64 ms`  |  `14.29 ms`  |
| [Day 17](2024/day17) |  `1.17 μs`  |  `4.87 μs`   |
| [Day 18](2024/day18) | `777.31 μs` |  `2.13 ms`   |
| [Day 19](2024/day19) |  `4.63 ms`  |  `35.08 ms`  |
| [Day 20](2024/day20) |  `2.24 ms`  |  `39.74 ms`  |
| [Day 21](2024/day21) |  `9.50 μs`  |  `92.96 μs`  |
| [Day 22](2024/day22) | `15.62 ms`  | `323.03 ms`  |
| [Day 23](2024/day23) | `25.69 ms`  | `107.90 ms`  |
| [Day 24](2024/day24) | `470.53 μs` |  `53.38 μs`  |
| [Day 25](2024/day25) | `263.66 μs` |    `0 ns`    |

### 2023

Benchmark results made on an AMD Ryzen 7 7700X processor (input parsing included).

| Day                  |  Part One   |  Part Two   |
| -------------------- | :---------: | :---------: |
| [Day 1](2023/day01)  | `39.19 μs`  | `492.84 μs` |
| [Day 2](2023/day02)  | `358.43 μs` | `358.24 μs` |
| [Day 3](2023/day03)  | `47.37 μs`  | `46.42 μs`  |
| [Day 4](2023/day04)  | `204.38 μs` | `206.16 μs` |
| [Day 5](2023/day05)  | `26.10 μs`  | `36.29 μs`  |
| [Day 6](2023/day06)  | `185.8 ns`  | `247.1 ns`  |
| [Day 7](2023/day07)  | `119.68 μs` | `120.35 μs` |
| [Day 8](2023/day08)  | `194.29 μs` |  `1.39 ms`  |
| [Day 9](2023/day09)  | `81.90 μs`  | `80.97 μs`  |
| [Day 10](2023/day10) |             |             |
| [Day 11](2023/day11) |             |             |
| [Day 12](2023/day12) |             |             |
| [Day 13](2023/day13) |             |             |
| [Day 14](2023/day14) |             |             |
| [Day 15](2023/day15) |             |             |
| [Day 16](2023/day16) |             |             |
| [Day 17](2023/day17) |             |             |
| [Day 18](2023/day18) |             |             |
| [Day 19](2023/day19) |             |             |
| [Day 20](2023/day20) |             |             |
| [Day 21](2023/day21) |             |             |
| [Day 22](2023/day22) |             |             |
| [Day 23](2023/day23) |             |             |
| [Day 24](2023/day24) |             |             |
| [Day 25](2023/day25) |             |             |
