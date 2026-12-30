package distro

import (
	"errors"
	"time"

	"github.com/FurqanSoftware/bullet/spec"
	"github.com/FurqanSoftware/bullet/ssh"
)

// ErrBadDistribution is returned when no supported distribution is detected on the server.
var ErrBadDistribution = errors.New("distro: unsupported distribution")

// Distro abstracts OS-specific operations on a remote server.
type Distro interface {
	InstallDocker() (bool, error)

	MkdirAll(name string) error
	Remove(name string) error
	Symlink(oldname, newname string) error
	Touch(name string) error
	Prune(name string, n int) error
	ReadFile(name string) ([]byte, error)
	WriteFile(name string, data []byte) error

	ExtractTar(name, dir string) error

	UpdateCurrent(app spec.Application, relDir string) error

	Build(app spec.Application, prog spec.Program) (bool, error)
	Restart(app spec.Application, prog spec.Program, no int) error
	Status(app spec.Application, prog spec.Program) ([]Status, error)
	Scale(app spec.Application, prog spec.Program, n int) (int, int, error)
	Log(app spec.Application, prog spec.Program, no int, options LogOptions) error
	Signal(app spec.Application, prog spec.Program, no int, signal string) error
	Reload(app spec.Application, prog spec.Program, no int, forceRestart bool) error

	CronEnable(app spec.Application, job spec.Job) error
	CronDisable(app spec.Application, job spec.Job) error
	CronStatus(app spec.Application, jobs []spec.Job) ([]CronStatus, error)
	CronRun(app spec.Application, job spec.Job, options CronRunOptions) error
	CronLog(app spec.Application, jobs []spec.Job, options LogOptions) error

	HostArch() (string, error)
	InstallSentinel(binary []byte) error

	Run(app spec.Application, prog spec.Program, options RunOptions) error
	RunHook(app spec.Application, prog spec.Program, hook spec.Hook) error

	Forward(app spec.Application, port string) error

	Df(options DfOptions) error
	Top() error
	Htop() error

	Shell() error

	Detect() (bool, error)
}

// Status represents the state of a container instance.
type Status struct {
	Program spec.Program
	No      int
	Up      bool
	Healthy bool
}

// CronStatus represents the state of a cron job on a server.
type CronStatus struct {
	Job spec.Job
	// Enabled is whether the job's timer is installed.
	Enabled bool
	// TimerState is the systemd state of the timer (e.g. "active").
	TimerState string
	// Next is when the timer triggers next, or zero if it isn't scheduled.
	Next time.Time
	// Running is whether the job is running now.
	Running bool
	// Last is when the job last started, or zero if there is no record of it.
	Last time.Time
	// Result is the systemd result of the last run (e.g. "success", "exit-code").
	Result string
	// ExitStatus is the exit status of the last run.
	ExitStatus int
}

// CronRunOptions configures the CronRun command.
type CronRunOptions struct {
	// NoWait returns once the job is started, instead of when it finishes.
	NoWait bool
}

// RunOptions configures the Run command.
type RunOptions struct {
	// TTY allocates a pseudo-terminal for the container. Without one, the
	// container's stdin, stdout and stderr are streamed separately.
	TTY bool
}

// LogOptions configures the Log and CronLog commands.
type LogOptions struct {
	// Lines is the number of lines to show from the end of the log, or "all".
	Lines string
	// Since limits output to entries newer than a duration (e.g. "2h") or a timestamp.
	Since string
	// Follow streams new entries until interrupted.
	Follow bool
	// Timestamps prefixes each line with its timestamp.
	Timestamps bool
}

// DfOptions configures the Df command.
type DfOptions struct {
	Watch     bool
	Arguments string
}

// New detects and returns a Distro implementation for the remote server.
func New(c *ssh.Client) (Distro, error) {
	for _, fn := range DistroFuncs {
		d := fn(c)
		ok, err := d.Detect()
		if err != nil {
			return nil, err
		}

		if ok {
			return d, nil
		}
	}
	return nil, ErrBadDistribution
}

// DistroFunc is a constructor for a Distro implementation.
type DistroFunc func(c *ssh.Client) Distro

// DistroFuncs is the registry of available distribution implementations.
var DistroFuncs = []DistroFunc{}
