# AGENTS.md

This file provides context for AI coding agents working on the `tablo` project.

## Project Overview

**tablo** is a CLI tool written in Go that renders CSV/JSON/JSONL/YAML data as pretty tables. It's designed for command-line data visualization with powerful features for data transformation and filtering.

### Key Capabilities

- **Multiple input formats**: JSON (including JSONC comments), JSONL (`.jsonl`/`.ndjson`), CSV, YAML, and direct stdin
- **Nested data handling**: Flatten nested objects and arrays with configurable depth
- **Column operations**: Select/exclude columns using glob patterns (`--select`, `--select-file`, `--exclude`, `--strict-select`)
- **Row operations**: Filter with expressions, sort by multiple columns, limit output
- **Multiple output styles**: Heavy, light, double, ASCII, Markdown, compact, borderless, HTML, CSV
- **Formatting controls**: Custom boolean strings, float precision, null values, wrapping/truncation, header case
- **Array handling**: Join non-object arrays into comma-separated strings (`--flatten-simple-arrays`), index object arrays when diving (`--dive`), and flatten JSON-array lines in JSONL into rows

## Project Structure

```
tablo/
├── cmd/tablo/          # CLI entry point (main.go) and e2e tests
├── internal/
│   ├── app/           # Application logic, validation, constants, and exit codes
│   ├── filter/        # Row filtering (--where expressions)
│   ├── flatten/       # Nested object/array flattening (--dive)
│   ├── input/         # Size-limited reading from files/stdin/strings
│   ├── num/           # Exact integer helpers shared by filter and sort
│   ├── parse/         # Format detection and parsers (JSON/JSONC, JSONL, YAML, CSV)
│   ├── render/        # Table rendering and output styles (go-pretty/v6)
│   ├── selectors/     # Column selection/exclusion logic
│   └── sort/          # Row sorting by columns
├── demo/data/         # Sample data files for testing
├── Makefile           # Build, test, release automation
├── go.mod             # Go module dependencies
└── README.md          # User documentation
```

## Technology Stack

- **Language**: Go 1.27.5
- **CLI Framework**: cobra (command-line interface)
- **Table Rendering**: go-pretty/v6 (table formatting)
- **Data Parsing**:
  - `gopkg.in/yaml.v3` (YAML)
  - `tidwall/jsonc` (JSON with comments)
  - stdlib `encoding/csv` and `encoding/json`
- **Text Processing**:
  - `golang.org/x/text` (text manipulation)
  - `golang.org/x/term` (terminal capabilities)

## Development Guidelines

### Building & Testing

```bash
# Build the binary
make build

# Run tests
make test

# Run full CI suite (tidy, lint, test, coverage >= 80%)
make ci

# Run the built binary
./bin/tablo -f demo/data/list.json
```

### Code Organization

- **`cmd/tablo/`**: Contains `main.go` (cobra flags, stdin check, exit handling) and `e2e_cli_test.go`
- **`internal/`**: All internal packages (not importable by external projects)
  - Each package focuses on a single responsibility
  - Packages communicate through explicit structs and functions
  - Keep parsing, filtering, and rendering concerns separate

### Versioning & Releases

- Version embedded at build time via `-ldflags`
- Development builds: `dev-<git-hash>[-dirty]`
- Release builds: `vMAJOR.MINOR.PATCH` (from git tags)

To create a release:

```bash
make TAG=vX.Y.Z tag    # Create and push tag
make release           # Build multi-platform binaries
```

## Common Tasks for AI Agents

### Adding a New Output Style

1. Add the style constant in `internal/app/constants.go`
2. Add it to `validateConfig` in `internal/app/app.go` and `--style` help text in `cmd/tablo/main.go`
3. Implement it in `internal/render/render.go` (`resolveStyle`, and `chooseRender` if using a distinct `go-pretty` render method)
4. Add tests and update `README.md` examples

### Adding a New Filter Operator

1. Update `Operator`, `String()`, and the `operators` list in `ParseCondition` in `internal/filter/filter.go`
2. Implement the matching/comparison logic in `matchesCondition` / `compareValues`
3. Add test cases in `internal/filter/filter_test.go`
4. Document in `README.md` under "Row filtering"

### Adding a New Input Format

1. Add the format constant, detection (`Detector.Detect`), and parser in `internal/parse/parse.go`
2. Add the format constant in `internal/app/constants.go`, allow it in `validateConfig` (`internal/app/app.go`), and update `--format` help text in `cmd/tablo/main.go`
3. Add tests in `internal/parse/parse_test.go` and sample data in `demo/data/`
4. Document in `README.md`

### Enhancing Flattening Logic

1. Modify `internal/flatten/` for new flattening rules
2. Consider impact on `--dive-path` and `--max-depth` flags
3. Ensure column selectors still work with flattened paths
4. Add test cases for edge cases

### Improving Performance

- Profile with `go test -bench=. -benchmem ./...` (benchmarks live in `internal/filter/filter_bench_test.go`)
- Focus on: parsing, flattening, filtering, sorting bottlenecks
- Memory allocations matter for large table rendering (input is buffered and capped at `MaxInputSizeMB = 50`)

## Testing Philosophy

- Unit tests for individual packages (parsing, filtering, sorting)
- Integration tests via `cmd/tablo/` with sample data
- Test edge cases: empty input, single values, deeply nested objects
- Use table-driven tests for multiple scenarios
- Test files live next to implementation files (`*_test.go`)
- `make cover` enforces `MIN_COVER ?= 80.0` (80% coverage threshold)

## Code Style

- Follow standard Go conventions (gofmt, go vet)
- Use meaningful variable names (prefer clarity over brevity)
- Document exported functions and types
- Keep functions focused and composable
- Avoid global state; pass dependencies explicitly

## Dependencies

When adding new dependencies:

- Prefer stdlib when possible
- Choose well-maintained, popular libraries
- Consider binary size impact (this is a CLI tool)
- Update `go.mod` with `go get`
- Run `make ci` to ensure compatibility

## User-Facing Changes

When adding features:

1. Update README.md with examples
2. Add sample data to `demo/data/` if needed
3. Consider backwards compatibility
4. Update CLI help text in cobra commands
5. Consider impact on existing flags and behaviors

## Debugging Tips

- Use `tablo -i '{...}' --dive` to see flattening behavior
- Add `--index-column` to track row numbers
- Compare `--style csv` output for data verification
- Check `demo/data/` files for test scenarios
- Use `go run cmd/tablo/main.go` for quick testing

## Key Abstractions

- **Rows**: `[]flatten.FlatKV` (`map[string]any`) during processing; `[][]any` inside `render.Model.Rows`
- **Flattening**: Convert nested structures to flat key-value pairs with dotted paths
- **Selectors**: Glob patterns matching column paths
- **Filters**: Conditional expressions evaluated against row values
- **Renderer**: `render.Render(model, opts)` formats `ModeRows` or `ModeObjectKV` models via `go-pretty/v6`

## Important Notes

- Column order is deterministic when not explicitly selected: `flatten.FlatKV.Keys()` sorts keys and `selectors.HeadersUnion()` keeps first-seen order across sorted row keys
- `--dive` changes the data structure significantly (dotted keys for nested objects, numeric indices for non-empty object arrays)
- Processing pipeline order: parse → normalize → flatten → filter → sort → limit → select → render; `--limit 1` on object arrays (without `--index-column`) switches to `ModeObjectKV` vertical layout
- Markdown, HTML, and CSV outputs all use `go-pretty/v6`'s `table.Writer` (`RenderMarkdown`, `RenderHTML`, `RenderCSV`) in `internal/render/render.go`
- Index columns are synthetic (`go-pretty` auto-index added at render time in `ModeRows` only)
- Structured error codes in `internal/app/errors.go` map to exit codes (0, 1, 2, 3, 4, 5)
- `internal/input/input.go` caps input size at 50 MB (`MaxInputSizeMB` in `internal/app/constants.go`)

## Getting Help

- See README.md for comprehensive user documentation
- Check Makefile targets for common development tasks
- Refer to individual package documentation in source files
- Use `go doc` for package/function documentation
