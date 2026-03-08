# go_errs

Tiny stdlib-first reusable error wrapper for Go modules.

## API

- `type Code string`
- `type Error struct { Op string; Code Code; Err error }`
- `func Wrap(op string, code Code, err error) error`
- `func IsCode(err error, code Code) bool`
- `func CodeOf(err error) (Code, bool)`

## Behavior Contract

- `Wrap(..., nil) == nil`
- `Wrap("", "", err) == err` (no extra wrapper)
- `Error` supports `Unwrap()` so `errors.Is` and `errors.As` work
- Error text format when all parts exist: `op: [code]: cause`
- `CodeOf` returns the nearest non-empty code in the unwrap chain

## Usage

```go
err := goerrs.Wrap("orders.Get", "not_found", sql.ErrNoRows)

if goerrs.IsCode(err, "not_found") {
	// handle domain condition
}
```

## Suggested Code Names

Use short, stable, lowercase snake_case values.

- `invalid_input` — caller provided invalid data
- `not_found` — requested resource does not exist
- `conflict` — operation conflicts with current state
- `unauthorized` — caller is not authenticated/allowed
- `timeout` — dependency call timed out
- `unavailable` — dependency/system temporarily unavailable
- `internal` — unexpected internal failure
