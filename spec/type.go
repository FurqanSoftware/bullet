package spec

import (
	"fmt"
	"time"
)

// Application defines the application and its programs, cron jobs, and deploy settings.
type Application struct {
	Name       string
	Identifier string
	Deploy     Deploy

	Programs    map[string]Program
	ProgramKeys []string `yaml:"-"`

	Cron Cron

	Hooks Hooks
}

// ExpandVars expands template variables in all program commands.
func (a *Application) ExpandVars(vars Vars) error {
	for k, prog := range a.Programs {
		err := prog.ExpandVars(vars)
		if err != nil {
			return fmt.Errorf("application.programs.%s.command: %w", k, err)
		}
		a.Programs[k] = prog
	}
	for i, hook := range a.Hooks.PostDeploy {
		var err error
		hook.Command, err = vars.Expand(hook.Command)
		if err != nil {
			return fmt.Errorf("application.hooks.post_deploy[%d].command: %w", i, err)
		}
		a.Hooks.PostDeploy[i] = hook
	}
	return nil
}

// Build defines the build image and script for the application.
type Build struct {
	Image  string
	Script []string
}

// Package defines the files included in a release tarball.
type Package struct {
	Contents []string
}

// Deploy configures the deployment behavior (e.g. symlink vs replace).
type Deploy struct {
	Current string
}

// Program defines a long-running service within the application.
type Program struct {
	Key         string `yaml:"-"`
	Name        string
	Command     string
	User        string
	Container   Container
	Ports       []string
	Volumes     []string
	Healthcheck *ProgramHealthcheck
	Scales      []Scale
	Reload      Reload

	Unsafe Unsafe
}

// ExpandVars expands template variables in the program's command.
func (p *Program) ExpandVars(vars Vars) error {
	var err error
	p.Command, err = vars.Expand(p.Command)
	if err != nil {
		return err
	}
	return nil
}

// Container configures the Docker image or build for a program.
type Container struct {
	Dockerfile     string
	Image          string
	Entrypoint     *string
	WorkingDir     *string `yaml:"working_dir"`
	ApplicationDir *string `yaml:"application_dir"`
}

// ProgramHealthcheck configures Docker's built-in health check for a program.
type ProgramHealthcheck struct {
	Command     string
	Interval    time.Duration
	Timeout     time.Duration
	Retries     int
	StartPeriod time.Duration `yaml:"start_period"`
}

// Scale defines a conditional scaling rule for a program.
type Scale struct {
	If string
	N  string
}

// Reload configures how a program's containers are reloaded on deploy.
type Reload struct {
	Method     string
	Signal     string
	Command    string
	PreCommand string `yaml:"pre_command"`
}

// Unsafe holds flags for unsafe container options.
type Unsafe struct {
	NetworkHost bool `yaml:"network_host"`
	Ulimits     []string
}

// Cron holds the scheduled jobs for the application.
type Cron struct {
	Jobs []Job
}

// Job returns the job with the given key, or an empty Job if not found.
func (c Cron) Job(k string) Job {
	for _, j := range c.Jobs {
		if j.Key == k {
			return j
		}
	}
	return Job{}
}

// Job defines a scheduled cron job.
type Job struct {
	Key         string
	Command     string
	Schedule    string
	Jitter      string
	Healthcheck JobHealthcheck
}

// JobHealthcheck configures health check pings for a cron job.
type JobHealthcheck struct {
	URL string
}

// Hooks holds commands that run in response to deployment events.
type Hooks struct {
	PostDeploy []Hook `yaml:"post_deploy"`
}

// PostDeployHook returns the post-deploy hook with the given key.
func (h Hooks) PostDeployHook(k string) (Hook, bool) {
	for _, hook := range h.PostDeploy {
		if hook.Key == k {
			return hook, true
		}
	}
	return Hook{}, false
}

// Hook defines a one-off command run in a container during a deployment event.
type Hook struct {
	Key     string
	Command string
	Program string
	Nodes   string
	Timeout time.Duration
}

// ProgramKey returns the key of the program whose image the hook runs in.
func (h Hook) ProgramKey() string {
	if h.Program == "" {
		return "shell"
	}
	return h.Program
}

// AllNodes reports whether the hook runs on every node rather than once.
func (h Hook) AllNodes() bool {
	return h.Nodes == "all"
}
