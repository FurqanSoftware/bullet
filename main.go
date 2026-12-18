package main

import (
	"errors"
	"log"
	"os"

	"github.com/FurqanSoftware/pog"
)

func main() {
	log.SetPrefix("\033[2K\r")
	log.SetFlags(0)

	pog.InitDefault()

	err := RootCmd.Execute()
	if err != nil {
		log.Print(err)
		os.Exit(exitCode(err))
	}
}

// exitCodeError is an error that sets the process's exit code.
type exitCodeError struct {
	err  error
	code int
}

func (e exitCodeError) Error() string { return e.err.Error() }

func (e exitCodeError) Unwrap() error { return e.err }

// exitCode returns the exit code for err: the code of an exitCodeError in its
// chain if it is non-zero, and 1 otherwise.
func exitCode(err error) int {
	var codeErr exitCodeError
	if errors.As(err, &codeErr) && codeErr.code != 0 {
		return codeErr.code
	}
	return 1
}
