package ubuntu

import (
	"testing"
	"time"

	"github.com/FurqanSoftware/bullet/distro"
	"github.com/FurqanSoftware/bullet/spec"
	. "github.com/onsi/gomega"
)

func TestCronStatus(t *testing.T) {
	const out = `Id=bullet_app_report.timer
LoadState=loaded
ActiveState=active
NextElapseUSecRealtime=Wed 2026-12-30 05:00:00 UTC
Result=success

Id=bullet_app_report.service
LoadState=loaded
ActiveState=inactive
Result=exit-code
ExecMainStartTimestamp=Wed 2026-12-30 04:00:00 UTC
ExecMainStatus=3

Id=bullet_app_sync.timer
LoadState=loaded
ActiveState=active
NextElapseUSecRealtime=
Result=success

Id=bullet_app_sync.service
LoadState=loaded
ActiveState=activating
Result=success
ExecMainStartTimestamp=Wed 2026-12-30 04:30:00 UTC
ExecMainStatus=0

Id=bullet_app_cleanup.timer
LoadState=not-found
ActiveState=inactive
NextElapseUSecRealtime=
Result=success

Id=bullet_app_cleanup.service
LoadState=not-found
ActiveState=inactive
Result=success
ExecMainStartTimestamp=
ExecMainStatus=0
`
	app := spec.Application{Identifier: "app"}
	units := parseUnits(out)

	for _, c := range []struct {
		key  string
		want distro.CronStatus
	}{
		{
			key: "report",
			want: distro.CronStatus{
				Enabled:    true,
				TimerState: "active",
				Next:       time.Date(2026, 12, 30, 5, 0, 0, 0, time.UTC),
				Last:       time.Date(2026, 12, 30, 4, 0, 0, 0, time.UTC),
				Result:     "exit-code",
				ExitStatus: 3,
			},
		},
		{
			key: "sync",
			want: distro.CronStatus{
				Enabled:    true,
				TimerState: "active",
				Running:    true,
				Last:       time.Date(2026, 12, 30, 4, 30, 0, 0, time.UTC),
				Result:     "success",
			},
		},
		{
			key: "cleanup",
			want: distro.CronStatus{
				TimerState: "inactive",
				Result:     "success",
			},
		},
	} {
		t.Run(c.key, func(t *testing.T) {
			g := NewWithT(t)
			job := spec.Job{Key: c.key}
			unit := cronUnit(app, job)
			c.want.Job = job
			g.Expect(cronStatus(job, units[unit+".timer"], units[unit+".service"])).To(Equal(c.want))
		})
	}
}
