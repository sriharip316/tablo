# tablo

A CLI tool to render CSV/JSON/JSONC/JSONL/YAML as pretty tables. It supports flattening of nested objects, selecting/excluding columns, filtering rows, and multiple output styles.

## Quick start

```bash
# From a JSON string
tablo -i '{"a":1,"b":2}'

# From a file
tablo -f demo/data/list.json

# From standard input
echo '{"a":1,"b":2}' | tablo
```

## Examples

### Flatten a JSON object to key/value pairs

Command:

```bash
tablo -i '{"a":{"b":1},"tags":["x","y",3]}' --dive --flatten-simple-arrays
```

Output:

```
┏━━━━━━┳━━━━━━━━━┓
┃ KEY  ┃ VALUE   ┃
┣━━━━━━╋━━━━━━━━━┫
┃ a.b  ┃ 1       ┃
┃ tags ┃ x, y, 3 ┃
┗━━━━━━┻━━━━━━━━━┛
```

Notes:

- `--dive` flattens nested objects (e.g., `a.b`).
- `--flatten-simple-arrays` converts arrays of primitives into a comma-separated string.

### YAML array of objects with selected columns and index

Command:

```bash
tablo -F yaml --index-column --select 'name,age' --style ascii <<'YAML'
- name: Alice
  age: 30
- name: Bob
  age: 31
YAML
```

Output:

```
+---+-------+-----+
|   | name  | age |
+---+-------+-----+
| 1 | Alice |  30 |
| 2 | Bob   |  31 |
+---+-------+-----+
```

Notes:

- `--select` accepts a comma-separated list of dotted paths. Use `--select-file` to load column selections from a file (one per line).
- `--index-column` adds an auto index column for row arrays.
- Use `--limit N` to restrict the number of printed rows.

### CSV input

Tablo can parse CSV files or piped CSV data. The first row is treated as headers, and subsequent rows as data objects (pass `--csv-no-header` for headerless CSV to generate `col0`, `col1`, ...).

Command:

```bash
tablo -f demo/data/users.csv --select name,score --where 'score>90'
```

Output:

```
┏━━━━━━━━━━━━━━━┳━━━━━━━┓
┃ name          ┃ score ┃
┣━━━━━━━━━━━━━━━╋━━━━━━━┫
┃ Alice Johnson ┃ 95.5  ┃
┃ Carol Davis   ┃ 92.8  ┃
┃ Grace Lee     ┃ 96.3  ┃
┗━━━━━━━━━━━━━━━┻━━━━━━━┛
```

### JSON Lines (JSONL) input

JSONL format (`.jsonl`, `.ndjson`) allows one JSON value per line. Arrays in JSONL are automatically flattened into individual rows. JSON input also supports JSONC comments (`//` and `/* */`, including `.jsonc` files).

Command:

```bash
tablo -f demo/data/users.jsonl --select name,department
```

Output:

```
┏━━━━━━━━━━━━━━━┳━━━━━━━━━━━━━┓
┃ name          ┃ department  ┃
┣━━━━━━━━━━━━━━━╋━━━━━━━━━━━━━┫
┃ Alice Johnson ┃ Engineering ┃
┃ Bob Smith     ┃ Marketing   ┃
┃ Carol Davis   ┃ Engineering ┃
┃ David Wilson  ┃ Sales       ┃
┃ Eve Brown     ┃ Design      ┃
┗━━━━━━━━━━━━━━━┻━━━━━━━━━━━━━┛
```

JSONL with arrays (each line contains an array that gets flattened):

```bash
tablo -f demo/data/users-array.jsonl --select name,active
```

Output:

```
┏━━━━━━━━━┳━━━━━━━━┓
┃ name    ┃ active ┃
┣━━━━━━━━━╋━━━━━━━━┫
┃ Alice   ┃ true   ┃
┃ Bob     ┃ false  ┃
┃ Carol   ┃ true   ┃
┃ David   ┃ true   ┃
┗━━━━━━━━━┻━━━━━━━━┛
```

### Array of primitives

Command:

```bash
tablo -i '[1,2,3,4]' --limit 3 --style markdown
```

Output:

```markdown
| VALUE |
| ----- |
| 1     |
| 2     |
| 3     |
```

### Sorting rows

Sort rows using the `--sort` flag with one or more column names (comma-separated, repeatable):

```bash
tablo -i '[{"name":"Charlie","age":35},{"name":"Alice","age":30},{"name":"Bob","age":25}]' --sort age
```

Output:

```
┏━━━━━┳━━━━━━━━━┓
┃ age ┃ name    ┃
┣━━━━━╋━━━━━━━━━┫
┃ 25  ┃ Bob     ┃
┃ 30  ┃ Alice   ┃
┃ 35  ┃ Charlie ┃
┗━━━━━┻━━━━━━━━━┛
```

#### Per-column sort direction

Specify direction per column using `+` (ascending, default) or `-` (descending) prefixes:

```bash
# Sort by department (ascending), then by age (descending)
tablo -f demo/data/users.json --sort 'department,-age'

# Explicit ascending prefix (same as no prefix)
tablo -f demo/data/users.json --sort '+name,-salary'

# Mixed directions with multiple columns
tablo -f demo/data/users.json --sort 'active,-salary,name'
```

#### Sort semantics

- **Numbers**: sorted numerically (exact for 64-bit integers and integer-vs-float comparisons)
- **Strings**: sorted lexicographically
- **Booleans**: `false` comes before `true`
- **Null values**: sorted first in ascending order (last in descending order)
- **Mixed types**: ranked `null < number < string < bool` (deterministic, transitive ordering)

Works with flattened paths when using `--dive` (e.g., `--sort 'user.name,-user.age'`).

Example:

```bash
tablo -f demo/data/users.json --sort 'department,age' --select 'name,department,age'
```

Output:

```
┏━━━━━━━━━━━━━━━┳━━━━━━━━━━━━━┳━━━━━┓
┃ name          ┃ department  ┃ age ┃
┣━━━━━━━━━━━━━━━╋━━━━━━━━━━━━━╋━━━━━┫
┃ Eve Brown     ┃ Design      ┃ 26  ┃
┃ Alice Johnson ┃ Engineering ┃ 28  ┃
┃ Carol Davis   ┃ Engineering ┃ 29  ┃
┃ Frank Miller  ┃ Engineering ┃ 38  ┃
┃ Grace Lee     ┃ Marketing   ┃ 31  ┃
┃ Bob Smith     ┃ Marketing   ┃ 34  ┃
┃ David Wilson  ┃ Sales       ┃ 42  ┃
┃ Henry Taylor  ┃ Sales       ┃ 45  ┃
┗━━━━━━━━━━━━━━━┻━━━━━━━━━━━━━┻━━━━━┛
```

### CSV and HTML output

Export data as CSV for use in spreadsheet applications:

```bash
tablo -i '[{"name":"John","age":30},{"name":"Jane","age":25}]' --style csv
```

Output:

```
age,name
30,John
25,Jane
```

Generate HTML tables for use in web applications:

```bash
echo '{"user":"admin","active":true}' | tablo --dive --style html
```

Output:

```html
<table class="go-pretty-table">
  <thead>
    <tr>
      <th>KEY</th>
      <th>VALUE</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>active</td>
      <td>true</td>
    </tr>
    <tr>
      <td>user</td>
      <td>admin</td>
    </tr>
  </tbody>
</table>
```

### Row filtering

Filter rows using the `--where` flag with condition expressions:

- `--where 'name=John'` - equality and inequality (`=`, `!=`)
- `--where 'age>25'` - numeric comparison (`>`, `>=`, `<`, `<=`)
- `--where 'active=true'` - boolean comparison
- `--where 'name~pattern'` - string contains (`~` for contains, `!~` for not contains)
- `--where 'email=~.*@example\.com'` - regex matching (`=~` for match, `!=~` for not match)

Multiple `--where` flags are combined using AND logic. This works with flattened paths when using `--dive`.

Example:

```bash
tablo -f demo/data/users.json --where 'department=Engineering' --where 'salary>75000' --select 'name,salary'
```

Output:

```
┏━━━━━━━━━━━━━━┳━━━━━━━━┓
┃ name         ┃ salary ┃
┣━━━━━━━━━━━━━━╋━━━━━━━━┫
┃ Carol Davis  ┃ 80000  ┃
┃ Frank Miller ┃ 85000  ┃
┗━━━━━━━━━━━━━━┻━━━━━━━━┛
```

### Formatting and output options

You can customize formatting when rendering rows:

- `--bool-str 'Y:N'` to render booleans as custom strings (default: `true:false`).
- `--precision 2` to format floats with 2 decimal places (default: `-1`, no change).
- `--null-str N/A` to customize missing/null values (default: `null`).
- `--no-header` to omit the header row; `--header-case original|upper|lower|title` to transform header casing.
- `--max-col-width N` (`0` = no limit), `--wrap off|word|char`, and `--truncate-suffix STR` (default: `…`) to control cell width and wrapping.
- `--output FILE` (`-o`) to write output to a file instead of stdout; `--quiet` to suppress error output on stderr.

Example:

```bash
tablo -i '[{"a":1.2345,"b":true},{"b":false}]' --style ascii --precision 2 --bool-str 'Y:N' --index-column
```

Output:

```
+---+------+---+
|   | a    | b |
+---+------+---+
| 1 | 1.23 | Y |
| 2 | null | N |
+---+------+---+
```

## Flattening controls

- `--dive` enables flattening of nested objects and arrays of objects.
  - `--dive-path k1 --dive-path k2` dives only into the listed top-level keys.
- `--max-depth N` limits flattening depth (`-1` = unlimited).
- `--flatten-simple-arrays` joins non-object arrays into comma-separated strings.

## Output styles

Choose a table style with `--style`:

- `heavy` (default), `light`, `double`, `ascii`, `markdown`, `compact`, `borderless`, `html`, `csv`.
- Force ASCII borders with `--ascii` (applies only to table styles).

## Selecting/excluding columns

Use dotted path expressions with glob support for each segment (`*` and `?`). Examples:

- Include: `--select 'user.*.name,meta.id'` (or load one pattern per line via `--select-file FILE`)
- Exclude: `--exclude 'debug.*'`
- Strict mode: `--strict-select` fails if any selected path is missing.

## Versioning & Releases

- Stable releases are tagged with semantic versions: `vMAJOR.MINOR.PATCH`.
- Binaries built from an exact tag report that tag (e.g., `v0.5.0`).
- Non-tag builds report a development identifier: `dev-<short-hash>` (or `dev` without git info).
- A `-dirty` suffix is appended if there are uncommitted changes.

To create a new release:

```
# ensure clean working tree and tests pass
make ci
# choose the next version and create a tag
make TAG=vX.Y.Z tag
# build multi-platform artifacts (automatically detects version from tag)
make release
```

The release process:

- `make tag` validates the working tree is clean and creates/pushes the git tag
- `make release` runs `release-check` to validate git state and builds for multiple platforms
- Release artifacts are built for: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, and windows/amd64.
- All binaries are placed in `dist/` along with a `sha256sums.txt` file.
