package main

import (
	"fmt"

	"github.com/FurqanSoftware/bullet/core"
	"github.com/spf13/cobra"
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
		return core.Run(s, currentConfiguration, args[0], args[1:])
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
