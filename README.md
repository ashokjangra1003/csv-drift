# CSV Drift

Detect moved, missing and newly added columns before a scheduled CSV import.

**Go 1.22+** · Standard library · Schema comparison

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a supplier reordering columns. To try your own data, send one JSON object to standard input.

```json
{"old":"sku,stock,price","new":"price,stock,cost"}
```

The result is written to standard output.

```json
{"sku":"missing","price":"moved 3 to 1","cost":"new"}
```

## How it works

Supply two CSV header records. A CSV reader handles quoted column names. After trimming spaces, names must be nonempty and unique. Moved columns use one-based positions. Unchanged columns are omitted.

Read [the implementation](headers.go) and [the test cases](headers_test.go) together. The tests also cover a quoted header and ambiguous names. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add an explicit rename map for migrations between suppliers.
