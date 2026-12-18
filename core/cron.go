package core

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/FurqanSoftware/bullet/cfg"
	"github.com/FurqanSoftware/bullet/distro"
	_ "github.com/FurqanSoftware/bullet/distro/ubuntu"
	"github.com/FurqanSoftware/bullet/scope"
	"github.com/FurqanSoftware/bullet/spec"
	"github.com/FurqanSoftware/pog"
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

// CronStatus prints the status of all cron jobs on the selected nodes.
func CronStatus(s scope.Scope, g cfg.Configuration, keys []string) error {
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

		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)

		for _, j := range s.Spec.Application.Cron.Jobs {
			err = d.CronStatus(s.Spec.Application, j, tw)
			if err != nil {
				return err
			}
		}
		err = tw.Flush()
		if err != nil {
			return err
		}
	}
	return nil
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
