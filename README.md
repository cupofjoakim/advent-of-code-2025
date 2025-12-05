# Advent of Code 2025

Go solutions for Advent of Code 2025.

## Generate a New Day

```bash
go run gen/main.go <day_number>
```

Example: `go run gen/main.go 6` creates `day_06/` with scaffolding.

## Run Solutions

```bash
# Run with test input (default)
go run day_01/main.go

# Run with real input
go run day_01/main.go real
```

## Run Tests

```bash
# Test a specific day
go test ./day_01

# Test all days
go test ./...
```

## Add to lib

The `lib/` module contains shared utilities. Current helpers:

- `ReadLines(path)` - read file as `[]string`
- `ReadRunes(path)` - read file as `[][]rune` (for grids)
- `ReadDigits(path)` - read file as `[][]int` (single digits)
- `Range` - inclusive integer range with `Contains`, `Overlaps`, `ParseRange`

To add new helpers, edit files in `lib/` and import with `"aoc/lib"`.
