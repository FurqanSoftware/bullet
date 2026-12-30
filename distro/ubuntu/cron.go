package ubuntu

import (
	"strconv"
	"strings"
	"time"

	"github.com/FurqanSoftware/bullet/distro"
	"github.com/FurqanSoftware/bullet/spec"
	"github.com/FurqanSoftware/bullet/ssh"
)

// systemdTimeLayout is the layout systemctl show prints timestamps in when run
// with TZ=UTC.
const systemdTimeLayout = "Mon 2006-01-02 15:04:05 MST"

// CronStatus returns the status of each of jobs, in order.
func (u *Ubuntu) CronStatus(app spec.Application, jobs []spec.Job) ([]distro.CronStatus, error) {
	if len(jobs) == 0 {
		return nil, nil
	}

	args := []string{
		"systemctl", "show",
		"--property=Id,LoadState,ActiveState,NextElapseUSecRealtime,Result,ExecMainStartTimestamp,ExecMainStatus",
	}
	for _, j := range jobs {
		unit := cronUnit(app, j)
		args = append(args, unit+".timer", unit+".service")
	}
	out, err := u.Client.Output("LC_ALL=C TZ=UTC " + ssh.QuoteArgs(args))
	if err != nil {
		return nil, err
	}

	units := parseUnits(string(out))
	status := make([]distro.CronStatus, 0, len(jobs))
	for _, j := range jobs {
		unit := cronUnit(app, j)
		status = append(status, cronStatus(j, units[unit+".timer"], units[unit+".service"]))
	}
	return status, nil
}

// CronRun starts the job's service. Unless options.NoWait is set, it waits for
// the job to finish, and returns an error if the job fails.
func (u *Ubuntu) CronRun(app spec.Application, job spec.Job, options distro.CronRunOptions) error {
	args := []string{"systemctl", "start"}
	if options.NoWait {
		args = append(args, "--no-block")
	}
	args = append(args, cronUnit(app, job)+".service")
	return u.Client.Run(ssh.QuoteArgs(args), false)
}

// cronUnit returns the name of the job's systemd units, without the suffix.
func cronUnit(app spec.Application, job spec.Job) string {
	return "bullet_" + app.Identifier + "_" + job.Key
}

// cronStatus builds the status of job from the properties of its units.
func cronStatus(job spec.Job, timer, service map[string]string) distro.CronStatus {
	exitStatus, _ := strconv.Atoi(service["ExecMainStatus"])
	return distro.CronStatus{
		Job:        job,
		Enabled:    timer["LoadState"] == "loaded",
		TimerState: timer["ActiveState"],
		Next:       parseSystemdTime(timer["NextElapseUSecRealtime"]),
		Running:    service["ActiveState"] == "activating",
		Last:       parseSystemdTime(service["ExecMainStartTimestamp"]),
		Result:     service["Result"],
		ExitStatus: exitStatus,
	}
}

// parseUnits parses the output of systemctl show for multiple units into a map
// of properties for each unit, keyed by unit name.
func parseUnits(out string) map[string]map[string]string {
	units := map[string]map[string]string{}
	for _, block := range strings.Split(out, "\n\n") {
		props := map[string]string{}
		for _, line := range strings.Split(block, "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				props[k] = v
			}
		}
		units[props["Id"]] = props
	}
	return units
}

// parseSystemdTime parses a timestamp printed by systemctl show. It returns the
// zero time if s is empty or not a timestamp.
func parseSystemdTime(s string) time.Time {
	t, err := time.Parse(systemdTimeLayout, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
