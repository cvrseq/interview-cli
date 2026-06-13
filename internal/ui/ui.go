package ui

import (
	"io"
	"os"

	"github.com/cvrseq/interview-cli/internal/models"
)

type Output struct {
	stdout   io.Writer
	stderr   io.Writer
	useColor bool
}

func NewOutput(stdout io.Writer, stderr io.Writer, useColor bool) *Output {
	return &Output{
		stdout:   os.Stdout,
		stderr:   os.Stderr,
		useColor: true,
	}
}

func (o *Output) Success() string {
	return string(models.KindSuccess)
}

func (o *Output) Warning() string {
	return string(models.KindWarning)
}

func (o *Output) Info() string {
	return string(models.KindInfo)
}

func (o *Output) OutError() string {
	return string(models.KindError)
}
