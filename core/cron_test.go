package core

import (
	"testing"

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
