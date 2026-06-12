# actorname

**actorname** generates pronounceable, sometimes even memorable, "actor names" — useful for unique hostnames, container names, blobs, etc.

## Library

```go
package main

import (
	"fmt"
	"log/slog"
	"os"

	actorname "github.com/markchristopherwest/golang-actorname"
)

func main() {
	// Optional: opt into the library's structured debug logging.
	actorname.SetLogger(slog.New(slog.NewTextHandler(os.Stderr,
		&slog.HandlerOptions{Level: slog.LevelDebug})))

	// Lenient API (never returns empty, logs and falls back on bad input):
	fmt.Println(actorname.Generate(2, "-"))

	// Strict API (validates input, returns errors):
	name, err := actorname.GenerateWithOptions(actorname.Options{
		Words:     2,
		Separator: ":",
		Letters:   6, // cap each word at 6 letters; 0 = unlimited
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(name)
}
```

The RNG is seeded automatically at startup and is safe for concurrent use.
`NonDeterministicMode()` is retained as a deprecated no-op. For reproducible
sequences (tests, fixtures) call `actorname.SetSeed(seed)`.

## CLI

```
go install github.com/markchristopherwest/golang-actorname/cmd/actorname@latest
```

```
usage: actorname [-w|--words INT] [-l|--letters INT] [-s|--separator STR] [-v|--verbose]
```

- `-w|--words` number of words in the name, default is 2
- `-l|--letters` maximum number of letters in each word, default is unlimited
- `-s|--separator` string used to separate name words, default is `-` (tilde and asterisk are rejected)
- `-v|--verbose` debug logging on stderr; the name itself always goes to stdout, so output stays pipeable

```
$ actorname
heather-locklear

$ actorname --words 1
locklear

$ actorname --separator ":"
courtney:thorne:smith

$ actorname -s "" 
jasonbateman

$ docker run --name "$(actorname)" alpine true
```

## Testing

```
go build ./... && go vet ./... && go test -race ./...
go test -fuzz=FuzzGenerateWithOptions -fuzztime=30s
go test -bench=. -benchmem
```

## License

Apache-2.0. See `LICENSE`.
