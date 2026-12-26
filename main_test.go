package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
	}, []clitest.Case{
		{Args: []string{"one"}, Stdin: stdin, Stdout: "b 2\na 10\na 10\nC 1\n"},
		{Args: []string{"-s", "one", "two"}, Stdin: stdin, Stdout: "b 2\ta 10\ta 10\tC 1\nx y\n"},
		{Args: []string{"-sd,", "one"}, Stdin: stdin, Stdout: "b 2,a 10,a 10,C 1\n"},
		{Args: []string{"one", "two"}, Stdin: stdin, Stdout: "b 2\tx y\na 10\t\na 10\t\nC 1\t\n"},
		{Args: []string{"-d,", "-", "two", "-"}, Stdin: stdin, Stdout: "b,x y,a\n"},
		{Args: []string{"two", "none"}, Stdin: stdin, Stdout: "x y\t\n", Stderr: "none", Status: 1},
		{Args: []string{`-d\\`, "two"}, Stdin: stdin, Stdout: "x y\n"},
		{Args: []string{`-d\`, "two"}, Stdin: stdin, Stderr: "unescaped backslash", Status: 1},
		{Args: []string{}, Stdin: stdin, Stdout: stdin},
		{Args: []string{"-s"}, Stdin: stdin, Stdout: "b\ta\n"},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
