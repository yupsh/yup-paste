// Command yup-paste joins lines.
package main

import (
	"slices"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-paste"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `paste [OPTION]... [FILE]...

Write one line for each line of the longest FILE: the lines of the FILEs, side
by side and separated by TABs. With -s, write the lines of each FILE as one line.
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

// build makes a column of each operand. Each "-" is a column of the standard input,
// so "paste - -" puts two adjacent lines side by side.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	if len(inv.Operands) == 0 {
		return inv.Input(), command.Paste(inv.Options...), nil
	}
	input := cli.Words(nil)
	columns := make(command.PasteColumns, len(inv.Operands))
	for i, operand := range inv.Operands {
		if operand == "-" {
			input = inv.File("-")
			continue
		}
		columns[i] = command.PasteSource(inv.File(cli.Operand(operand)))
	}
	return input, command.Paste(slices.Concat(inv.Options, []command.Option{columns})...), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
