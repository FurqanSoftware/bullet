package core

import (
	"fmt"
	"os"
	"time"

	"github.com/FurqanSoftware/bullet/cfg"
	"github.com/FurqanSoftware/bullet/distro"
	_ "github.com/FurqanSoftware/bullet/distro/ubuntu"
	"github.com/FurqanSoftware/bullet/scope"
	"github.com/FurqanSoftware/bullet/spec"
	"github.com/FurqanSoftware/pog"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// CronEnable enables the specified cron jobs on all selected nodes.
func CronEnable(s scope.Scope, g cfg.Configuration, keys []string) error {
	jobs, err := cronJobs(s.Spec.Application.Cron, keys)
	if err != nil {
		return err
	}

	for _, n := range s.Nodes {
		pog.SetStatus(pogConnecting(n))
		c, err := sshDial(n, g)
		if err != nil {
			return err
		}
		pog.Infof("Connected to %s", n.Label())
		pog.SetStatus(nil)

		d, err := distro.New(c)
		if err != nil {
			return err
		}

		pog.Info("Enabling cron job(s)")
		for _, j := range jobs {
			err = d.CronEnable(s.Spec.Application, j)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// CronDisable disables the specified cron jobs on all selected nodes.
func CronDisable(s scope.Scope, g cfg.Configuration, keys []string) error {
	jobs, err := cronJobs(s.Spec.Application.Cron, keys)
	if err != nil {
		return err
	}

	for _, n := range s.Nodes {
		pog.SetStatus(pogConnecting(n))
		c, err := sshDial(n, g)
		if err != nil {
			return err
		}
		pog.Infof("Connected to %s", n.Label())
		pog.SetStatus(nil)

		d, err := distro.New(c)
		if err != nil {
			return err
		}

		pog.Info("Disabling cron job(s)")
		for _, j := range jobs {
			err = d.CronDisable(s.Spec.Application, j)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// CronStatus prints a table of the status of all cron jobs on the selected
// nodes.
func CronStatus(s scope.Scope, g cfg.Configuration) error {
	jobs := s.Spec.Application.Cron.Jobs
	if len(jobs) == 0 {
		pog.Info("No cron jobs defined")
		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Header.Formatting.AutoFormat = tw.Off
	})
	table.Header("Node", "Job", "Timer", "Next Run", "Last Run", "Last Result")

	for _, n := range s.Nodes {
		pog.SetStatus(pogConnecting(n))
		c, err := sshDial(n, g)
		if err != nil {
			return err
		}
		pog.Infof("Connected to %s", n.Label())
		pog.SetStatus(nil)

		d, err := distro.New(c)
		if err != nil {
			return err
		}

		pog.SetStatus(pogText("Checking cron jobs"))
		status, err := d.CronStatus(s.Spec.Application, jobs)
		if err != nil {
			return err
		}
		pog.SetStatus(nil)

		name := n.Name
		if name == "" {
			name = n.Host
		}
		now := time.Now()
		for _, st := range status {
			err = table.Append(cronStatusRow(name, st, now))
			if err != nil {
				return err
			}
		}
	}

	return table.Render()
}

// cronStatusRow returns the table cells for the status of a cron job on node.
func cronStatusRow(node string, st distro.CronStatus, now time.Time) []string {
	timer := "disabled"
	if st.Enabled {
		timer = st.TimerState
	}

	result := "-"
	switch {
	case st.Running:
		result = "running"
	case st.Last.IsZero():
	case st.Result == "exit-code":
		result = fmt.Sprintf("failed (exit %d)", st.ExitStatus)
	case st.Result != "success":
		result = fmt.Sprintf("failed (%s)", st.Result)
	default:
		result = "success"
	}

	return []string{node, st.Job.Key, timer, formatCronTime(st.Next, now), formatCronTime(st.Last, now), result}
}

// formatCronTime formats t in now's location, along with how far it is from
// now. It returns "-" if t is zero.
func formatCronTime(t, now time.Time) string {
	if t.IsZero() {
		return "-"
	}
	at := t.In(now.Location()).Format("2006-01-02 15:04")
	if t.After(now) {
		return fmt.Sprintf("%s (in %s)", at, formatCronDuration(t.Sub(now)))
	}
	return fmt.Sprintf("%s (%s ago)", at, formatCronDuration(now.Sub(t)))
}

// formatCronDuration formats d using its two largest units, down to minutes.
func formatCronDuration(d time.Duration) string {
	days, hours, minutes := int(d.Hours())/24, int(d.Hours())%24, int(d.Minutes())%60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, minutes)
	case minutes > 0:
		return fmt.Sprintf("%dm", minutes)
	}
	return "<1m"
}

// CronLog prints the journal output of the specified cron jobs, or of all cron
// jobs if keys is empty, on the first selected node.
func CronLog(s scope.Scope, g cfg.Configuration, keys []string, options distro.LogOptions) error {
	jobs := s.Spec.Application.Cron.Jobs
	if len(keys) > 0 {
		var err error
		jobs, err = cronJobs(s.Spec.Application.Cron, keys)
		if err != nil {
			return err
		}
	}
	if len(jobs) == 0 {
		return fmt.Errorf("no cron jobs defined")
	}

	pog.SetStatus(pogConnecting(s.Nodes[0]))
	c, err := sshDial(s.Nodes[0], g)
	if err != nil {
		return err
	}
	pog.Infof("Connected to %s", s.Nodes[0].Label())
	pog.SetStatus(nil)

	d, err := distro.New(c)
	if err != nil {
		return err
	}

	return d.CronLog(s.Spec.Application, jobs, options)
}

// cronJobs returns the jobs in cron with the given keys, in order. It returns
// an error if any key doesn't name a job.
func cronJobs(cron spec.Cron, keys []string) ([]spec.Job, error) {
	jobs := make([]spec.Job, 0, len(keys))
	for _, k := range keys {
		j := cron.Job(k)
		if j.Command == "" {
			return nil, fmt.Errorf("bad job key %q", k)
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}
