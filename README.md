# sysdeps-report

sysdeps-report walks a set of ELF binaries, reads their DT_NEEDED entries, and
reports which shared libraries resolve against a search path. It reads the
binary list from arguments, a file, or stdin, and prints a table or JSON.

## Quick start

```
go install github.com/ladmalachin/sysdeps-report@latest
sysdeps bin/app bin/worker --search /lib:/usr/lib
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--missing-only` | `false` | Print only libraries that resolve to nothing. |
| `--json` | `false` | Emit an array of dependency records. |
| `--search` | `/lib:/usr/lib` | Colon separated library directories. |
| `--list` | empty | File with one binary path per line. |

Positional arguments are binary paths. With no arguments and no `--list`,
paths are read from stdin, one per line; blank lines and `#` comments are
skipped.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Every dependency resolved. |
| 1 | Usage or I/O error. |
| 2 | At least one library is missing. |

## Sample run

`binaries.txt`:

```
bin/app
bin/worker
```

```
sysdeps --list binaries.txt --search /lib:/opt/lib --missing-only
```

```
BINARY      LIBRARY      STATUS
bin/app     libz.so.1    missing
bin/worker  libssl.so.3  missing
```

The JSON form keeps the resolved path for hits and omits it for misses:

```
sysdeps bin/app --json
```

```
[
  {
    "binary": "bin/app",
    "library": "libc.so.6",
    "resolved": "/lib/libc.so.6",
    "missing": false
  }
]
```

## Tests

```
go test ./...
```

Tests cover search path ordering, absolute dependency names, and report
formatting; parsing uses `debug/elf` so the build needs no cgo.
