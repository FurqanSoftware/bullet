package main

import (
	"strings"

	"github.com/FurqanSoftware/bullet/scope"
	"github.com/FurqanSoftware/bullet/spec"
	"github.com/spf13/cobra"
)

func completeProgramKeys(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	s, err := spec.ParseFile("Bulletspec")
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	keys := make([]string, 0, len(s.Application.Programs))
	for k := range s.Application.Programs {
		keys = append(keys, k)
	}
	return keys, cobra.ShellCompDirectiveNoFileComp
}

func completeProgramKeysColon(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	s, err := spec.ParseFile("Bulletspec")
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	// If user already typed "web:", don't complete further (instance number is freeform).
	if strings.Contains(toComplete, ":") {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	keys := make([]string, 0, len(s.Application.Programs))
	for k := range s.Application.Programs {
		keys = append(keys, k)
	}
	return keys, cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveNoSpace
}

func completeProgramKeysEquals(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	s, err := spec.ParseFile("Bulletspec")
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	// If user already typed "web=", don't complete further (count is freeform).
	if strings.Contains(toComplete, "=") {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	keys := make([]string, 0, len(s.Application.Programs))
	for k := range s.Application.Programs {
		keys = append(keys, k+"=")
	}
	return keys, cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveNoSpace
}

func completeHookKeys(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	s, err := spec.ParseFile("Bulletspec")
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	keys := make([]string, 0, len(s.Application.Hooks.PostDeploy))
	for _, h := range s.Application.Hooks.PostDeploy {
		keys = append(keys, h.Key)
	}
	return keys, cobra.ShellCompDirectiveNoFileComp
}

func completeCronJobKeys(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	s, err := spec.ParseFile("Bulletspec")
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	keys := make([]string, 0, len(s.Application.Cron.Jobs))
	for _, j := range s.Application.Cron.Jobs {
		keys = append(keys, j.Key)
	}
	return keys, cobra.ShellCompDirectiveNoFileComp
}

func completeSelect(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	g, err := loadConfiguration(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	nodes, err := scope.ParseNodeSet(g.Hosts, g.Port, g.Identity)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return selectCompletions(nodes, toComplete), cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveNoSpace
}

// selectCompletions returns completions for the last item of a --select
// value: the names of nodes not already listed, each prefixed with the items
// before it.
func selectCompletions(nodes []scope.Node, toComplete string) []string {
	prefix := ""
	chosen := map[string]bool{}
	if i := strings.LastIndex(toComplete, ","); i >= 0 {
		prefix = toComplete[:i+1]
		for _, item := range strings.Split(toComplete[:i], ",") {
			chosen[strings.TrimSpace(item)] = true
		}
	}
	last := toComplete[len(prefix):]

	completions := []string{}
	for _, n := range nodes {
		name := nodeName(n)
		if name == "" || chosen[name] || !strings.HasPrefix(name, last) {
			continue
		}
		chosen[name] = true
		completions = append(completions, prefix+name)
	}
	return completions
}
