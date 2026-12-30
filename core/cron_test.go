package core

import (
	"testing"
	"time"

	"github.com/FurqanSoftware/bullet/distro"
	"github.com/FurqanSoftware/bullet/spec"
	. "github.com/onsi/gomega"
)

func TestCronJobs(t *testing.T) {
	cron := spec.Cron{
		Jobs: []spec.Job{
			{Key: "cleanup", Command: "node cleanup.js"},
			{Key: "report", Command: "node report.js"},
		},
	}

	for _, c := range []struct {
		name     string
		keys     []string
		wantKeys []string
		wantErr  string
	}{
		{
			name:     "in given order",
			keys:     []string{"report", "cleanup"},
			wantKeys: []string{"report", "cleanup"},
		},
		{
			name:    "unknown key after a valid one",
			keys:    []string{"cleanup", "3"},
			wantErr: `bad job key "3"`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)

			jobs, err := cronJobs(cron, c.keys)
			if c.wantErr != "" {
				g.Expect(err).To(MatchError(c.wantErr))
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
			keys := []string{}
			for _, j := range jobs {
				keys = append(keys, j.Key)
			}
			g.Expect(keys).To(Equal(c.wantKeys))
		})
	}
}

func TestCronStatusRow(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.FixedZone("", 6*60*60))
	job := spec.Job{Key: "report"}

	for _, c := range []struct {
		name   string
		status distro.CronStatus
		want   []string
	}{
		{
			name:   "disabled",
			status: distro.CronStatus{Job: job, TimerState: "inactive", Result: "success"},
			want:   []string{"web-1", "report", "disabled", "-", "-", "-"},
		},
		{
			name:   "never run",
			status: distro.CronStatus{Job: job, Enabled: true, TimerState: "active", Next: now.Add(50 * time.Hour), Result: "success"},
			want:   []string{"web-1", "report", "active", "2027-01-01 14:00 (in 2d 2h)", "-", "-"},
		},
		{
			name: "succeeded, with times in another zone",
			status: distro.CronStatus{
				Job: job, Enabled: true, TimerState: "active", Result: "success",
				Next: time.Date(2026, 12, 30, 6, 0, 30, 0, time.UTC),
				Last: time.Date(2026, 12, 30, 4, 45, 0, 0, time.UTC),
			},
			want: []string{"web-1", "report", "active", "2026-12-30 12:00 (in <1m)", "2026-12-30 10:45 (1h 15m ago)", "success"},
		},
		{
			name:   "failed with exit status",
			status: distro.CronStatus{Job: job, Enabled: true, TimerState: "active", Last: now.Add(-5 * time.Minute), Result: "exit-code", ExitStatus: 3},
			want:   []string{"web-1", "report", "active", "-", "2026-12-30 11:55 (5m ago)", "failed (exit 3)"},
		},
		{
			name:   "failed otherwise",
			status: distro.CronStatus{Job: job, Enabled: true, TimerState: "active", Last: now.Add(-5 * time.Minute), Result: "timeout"},
			want:   []string{"web-1", "report", "active", "-", "2026-12-30 11:55 (5m ago)", "failed (timeout)"},
		},
		{
			name:   "running",
			status: distro.CronStatus{Job: job, Enabled: true, TimerState: "active", Running: true, Last: now.Add(-5 * time.Minute), Result: "success"},
			want:   []string{"web-1", "report", "active", "-", "2026-12-30 11:55 (5m ago)", "running"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(cronStatusRow("web-1", c.status, now)).To(Equal(c.want))
		})
	}
}

func TestCheckCronRunnable(t *testing.T) {
	ready := distro.CronStatus{Job: spec.Job{Key: "cleanup"}, Enabled: true}

	for _, c := range []struct {
		name    string
		status  distro.CronStatus
		wantErr string
	}{
		{
			name:   "enabled",
			status: distro.CronStatus{Job: spec.Job{Key: "report"}, Enabled: true},
		},
		{
			name:    "not enabled",
			status:  distro.CronStatus{Job: spec.Job{Key: "report"}},
			wantErr: "cron job report is not enabled, enable it first with cron:enable report",
		},
		{
			name:    "already running",
			status:  distro.CronStatus{Job: spec.Job{Key: "report"}, Enabled: true, Running: true},
			wantErr: "cron job report is already running",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			err := checkCronRunnable([]distro.CronStatus{ready, c.status})
			if c.wantErr != "" {
				g.Expect(err).To(MatchError(c.wantErr))
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
		})
	}
}
