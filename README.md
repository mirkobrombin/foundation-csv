# csv

Reads and writes comma-separated values as [RFC 4180](https://www.rfc-editor.org/rfc/rfc4180)
describes them, with the choices Go's `encoding/csv` makes where the RFC leaves room.

- `NewReader` reads a document that arrives in parts: `Feed` takes the next part, `Next` returns
  each record as soon as it is complete, and `End` says that the document is over. `Parse` reads a
  whole one.
- `Options` choose the separator, lines to skip as comments, blanks to drop before a field, and
  whether records may differ in length.
- A malformed document stops the reader with a `Problem`: what is wrong, the line and the column.
- `NewHeader` takes the names from the first record and `Field` finds a field by name.
- `Line` writes a record, quoting only the fields that need it.

Empty lines are skipped, and a line end inside a quoted field reads as one line feed.

## Use

```
dependency csv ^0.1.0 registry foundation
```

```foundation
import csv

fn records(document String) usize {
    const found = csv.Parse(document, csv.Options {}) else problem {
        print(problem.Text())
        return 0
    }
    found.Len()
}
```

`go run .` in `gen/` prints the test vectors: 400 documents and what `encoding/csv` reads in them.
The tests read each one whole and byte by byte.

## License

MIT OR Apache-2.0.
