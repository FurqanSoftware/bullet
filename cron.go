package main

import (
	"github.com/FurqanSoftware/bullet/core"
	"github.com/FurqanSoftware/bullet/distro"
	"github.com/spf13/cobra"
)

var flagCronRunNoWait bool

var CronEnableCmd = &cobra.Command{
	Use:               "cron:enable [job ...]",
	Short:             "Enable cron jobs",
	Long: `Create systemd timer and service units for the specified cron jobs
and enable them on the selected nodes.`,
	ValidArgsFunction: completeCronJobKeys,
	RunE: func(cmd *cobra.Command, args []string) error {
		return core.CronEnable(currentScope, currentConfiguration, args)
	},
}

var CronDisableCmd = &cobra.Command{
	Use:               "cron:disable [job ...]",
	Short:             "Disable cron jobs",
	Long: `Stop and remove systemd timer and service units for the specified
cron jobs on the selected nodes.`,
	ValidArgsFunction: completeCronJobKeys,
	RunE: func(cmd *cobra.Command, args []string) error {
		return core.CronDisable(currentScope, currentConfiguration, args)
	},
}

var CronStatusCmd = &cobra.Command{
	Use:   "cron:status",
	Short: "Show cron job status",
	Long: `Print a table of all cron jobs on the selected nodes, showing whether
each timer is active, when it will next trigger, and when the job last ran
and with what result.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return core.CronStatus(currentScope, currentConfiguration)
	},
}

var CronRunCmd = &cobra.Command{
	Use:   "cron:run [job ...]",
	Short: "Run cron jobs now",
	Long: `Run the specified cron jobs immediately on the selected node, one after
another, without affecting their schedules. The jobs must be enabled on the
node.

Waits for each job to finish, and stops at the first that fails. With
--no-wait, starts all the jobs and returns. Interrupting the command doesn't
stop a job that has started.`,
	Args:              cobra.MinimumNArgs(1),
	ValidArgsFunction: completeCronJobKeys,
	Annotations:       singleNodeAnnotations,
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := NewSelector().Node(currentScope)
		if err != nil {
			return err
		}
		return core.CronRun(s, currentConfiguration, args, distro.CronRunOptions{
			NoWait: flagCronRunNoWait,
		})
	},
}

var CronLogCmd = &cobra.Command{
	Use:   "cron:log [job ...]",
	Short: "Tail cron job logs",
	Long: `Stream the output of cron jobs from the systemd journal on the selected
node. Shows the last 10 lines, then follows new output.

Without arguments, shows logs of all cron jobs interleaved. When more than
one job is shown, or with --timestamps, each line is prefixed with its
timestamp and unit name.`,
	ValidArgsFunction: completeCronJobKeys,
	Annotations:       singleNodeAnnotations,
	RunE: func(cmd *cobra.Command, args []string) error {
		options, err := logOptions()
		if err != nil {
			return err
		}

		s, err := NewSelector().Node(currentScope)
		if err != nil {
			return err
		}
		return core.CronLog(s, currentConfiguration, args, options)
	},
}

func init() {
	RootCmd.AddCommand(CronEnableCmd)
	RootCmd.AddCommand(CronDisableCmd)
	RootCmd.AddCommand(CronStatusCmd)

	CronRunCmd.Flags().BoolVar(&flagCronRunNoWait, "no-wait", false, "return once the jobs are started instead of waiting for them to finish")
	RootCmd.AddCommand(CronRunCmd)

	addLogFlags(CronLogCmd)
	RootCmd.AddCommand(CronLogCmd)
}
