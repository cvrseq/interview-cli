package main

import (
	"os"

	"github.com/cvrseq/interview-cli/internal/ui"
)

func main() {
	out := ui.NewOutput(os.Stdout, os.Stderr, true)

	out.Success()
	out.Warning()
	out.Info()
	out.OutError()
}
