Console
=======

Console is a Go library for building command-line applications, inspired by
Symfony's Console component for PHP.

## Your first command

In an empty directory, create a Go module and install Console.

```sh
go mod init example.com/text
go get github.com/symfony-cli/console
```

Save this as `main.go`. The `count` command takes one required argument, `text`.
It counts Unicode code points by default. The `--bytes` flag switches to bytes.
Flags are called *options* in PHP's Symfony Console.

```go
package main

import (
	"os"
	"unicode/utf8"

	"github.com/symfony-cli/console"
	"github.com/symfony-cli/terminal"
)

var version = "dev"

func main() {
	app := &console.Application{
		Name:    "text",
		Version: version,
		Commands: []*console.Command{
			{
				Name:  "count",
				Usage: "Count code points or bytes",
				Args:  console.ArgDefinition{{Name: "text", Description: "Text to count"}},
				Flags: []console.Flag{
					&console.BoolFlag{Name: "bytes", Usage: "Count bytes instead"},
				},
				Action: count,
			},
		},
	}
	app.MustRun(os.Args)
}

func count(c *console.Context) error {
	text := c.Args().Get("text")
	n, unit := utf8.RuneCountInString(text), "code points"
	if c.Bool("bytes") {
		n, unit = len(text), "bytes"
	}
	if terminal.IsVerbose() {
		terminal.Println("Counting", unit)
	}
	_, err := terminal.Printf("<info>%d</>\n", n)
	return err
}
```

Try both modes with the same UTF-8 input. The `é` in `café` takes two bytes.

```sh
go run . count café            # 4
go run . -v count --bytes café # Counting bytes, then 5
go run . count --help
```

The built-in `-v` flag enables verbose output. The terminal styles the number
between `<info>` and `</>` when colors are enabled. Use `--ansi` or `--no-ansi`
before the command to force colors on or off.

## Set the version at build time

The built-in `-V` flag prints the application version. Override the default
`dev` value with Go's linker flag `-X` when building a release.

```sh
go build -ldflags="-X main.version=1.2.3" -o text .
./text -V
```
