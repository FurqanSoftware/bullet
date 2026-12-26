package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/FurqanSoftware/bullet/cfg"
	"github.com/FurqanSoftware/bullet/scope"
	"github.com/FurqanSoftware/bullet/spec"
	"github.com/spf13/cobra"
)

// selectPrompt is the value --select takes when given without one, meaning
// the user is prompted to select nodes.
const selectPrompt = "?"

var (
	flagConfig string
	flagSelect string

	currentScope         scope.Scope
	currentConfiguration cfg.Configuration
)

// RootCmd is the top-level Cobra command for the bullet CLI.
var RootCmd = &cobra.Command{
	Use:           "bullet",
	Short:         "Bullet is a fast application deployment tool",
	Long:          `Bullet is a fast and flexible application deployment tool built by Furqan Software and friends. Complete documentation is available at https://bullettool.com/.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		for c := cmd; c != nil; c = c.Parent() {
			if c.Name() == "completion" || c.Name() == "help" {
				return nil
			}
		}

		printBanner()

		g, err := loadConfiguration(cmd)
		if err != nil {
			return err
		}

		s := scope.Scope{}
		s.Spec, err = spec.ParseFile("Bulletspec")
		if err != nil {
			return err
		}
		if err := s.Spec.ExpandVars(g.Vars); err != nil {
			return err
		}

		s.Nodes, err = scope.ParseNodeSet(g.Hosts, g.Port, g.Identity)
		if err != nil {
			return err
		}

		currentScope = s
		currentConfiguration = g

		if cmd.Flags().Changed("select") {
			currentScope, err = selectScope(NewSelector(), currentScope, flagSelect, cmd.Annotations[annotationNodes] == "single")
			if err != nil {
				return fmt.Errorf("%s: %w", cmd.Name(), err)
			}
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

// loadConfiguration builds the configuration from the Bulletcfg file named by
// --config, BULLET_* environment variables and cmd's flags. It returns an error
// if --config names a file that does not exist.
func loadConfiguration(cmd *cobra.Command) (cfg.Configuration, error) {
	l := cfg.NewLoader()
	if flagConfig != "" {
		l.ParseFile("Bulletcfg." + flagConfig)
	}
	return l.
		ApplyEnvironment().
		ApplyFlags(cmd.Flags()).
		Configuration()
}

func init() {
	RootCmd.PersistentFlags().StringVarP(&flagConfig, "config", "c", "", "Name of the configuration to apply")
	RootCmd.PersistentFlags().StringVarP(&flagSelect, "select", "s", "", "Select nodes by name, index or range (e.g. --select=web-1,3-4), or prompt to select them if no value is given")
	RootCmd.PersistentFlags().Lookup("select").NoOptDefVal = selectPrompt
	RootCmd.RegisterFlagCompletionFunc("config", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		matches, _ := filepath.Glob("Bulletcfg.*")
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, strings.TrimPrefix(m, "Bulletcfg."))
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	})
	RootCmd.RegisterFlagCompletionFunc("select", completeSelect)
	cfg.AddFlags(RootCmd.PersistentFlags())
}
