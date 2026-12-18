package main

import (
	"errors"
	"fmt"

	"github.com/FurqanSoftware/bullet/core"
	bssh "github.com/FurqanSoftware/bullet/ssh"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

var RunCmd = &cobra.Command{
	Use:               "run program [-- command ...]",
	Short:             "Run a one-off program container",
	Long: `Start an interactive container for the given program and remove it
after it exits. Useful for running management commands or debugging.

By default the container runs the program's command from the Bulletspec.
Pass a command after "--" to run that instead, in the same image and with
the same environment and volumes (e.g. "run shell -- ./ctl migrate").`,
	Args:              runArgs,
	ValidArgsFunction: completeProgramKeys,
	Annotations:       singleNodeAnnotations,
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := NewSelector().Node(currentScope)
		if err != nil {
			return err
		}
		err = core.Run(s, currentConfiguration, args[0], args[1:])
		if errors.Is(err, bssh.ErrInterrupted) {
			return exitCodeError{err: err, code: 130}
		}
		var exitErr *ssh.ExitError
		if errors.As(err, &exitErr) {
			return exitCodeError{err: err, code: exitErr.ExitStatus()}
		}
		return err
	},
}

// runArgs accepts a program key, optionally followed by "--" and a command.
func runArgs(cmd *cobra.Command, args []string) error {
	dash := cmd.ArgsLenAtDash()
	if dash == -1 && len(args) == 1 || dash == 1 && len(args) > 1 {
		return nil
	}
	return fmt.Errorf(`requires a program key, optionally followed by "--" and a command`)
}

func init() {
	RootCmd.AddCommand(RunCmd)
}
