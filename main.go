// Command yup-paste joins lines.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-paste"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `paste [OPTION]... [FILE]
paste -s [OPTION]... [FILE]...

Write the lines of FILE. With -s, write the lines of each FILE as one line,
separated by TABs.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "paste",
		Summary:  "merge lines of files",
		Synopsis: synopsis,
		Build:    build,
		Flags: []cli.Flag[command.Settings]{
			cli.Text[command.PasteDelimiter]("delimiters", "d", "use characters from LIST instead of TABs"),
			cli.Bool("serial", "s", "paste one file at a time instead of in parallel", command.PasteSerial),
		},
	}
}

// build refuses a second file without -s, because Paste reads one input.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	if len(inv.Operands) > 1 && !inv.Has("serial") {
		return nil, nil, cli.ErrExtraOperand.With(nil, inv.Operands[1])
	}
	return cli.Each(command.Paste)(inv)
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
