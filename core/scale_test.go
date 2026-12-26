package core

import (
	"testing"

	"github.com/FurqanSoftware/bullet/scope"
	"github.com/FurqanSoftware/bullet/spec"
	. "github.com/onsi/gomega"
)

func TestNewComposition(t *testing.T) {
	app := spec.Application{
		Programs: map[string]spec.Program{
			"web":    {Key: "web"},
			"worker": {Key: "worker"},
		},
	}

	for _, c := range []struct {
		name    string
		args    []string
		want    map[string]int
		wantErr string
	}{
		{
			name: "no args",
			args: nil,
			want: map[string]int{},
		},
		{
			name: "valid",
			args: []string{"web=4", "worker=0"},
			want: map[string]int{"web": 4, "worker": 0},
		},
		{
			name:    "missing count",
			args:    []string{"3"},
			wantErr: `bad argument "3": must be program=count`,
		},
		{
			name:    "unknown program",
			args:    []string{"web=2", "cache=1"},
			wantErr: `unknown program key "cache"`,
		},
		{
			name:    "non-numeric count",
			args:    []string{"web=many"},
			wantErr: `bad argument "web=many": count must be a non-negative integer`,
		},
		{
			name:    "negative count",
			args:    []string{"web=-1"},
			wantErr: `bad argument "web=-1": count must be a non-negative integer`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)

			comp, err := NewComposition(app, c.args)
			if c.wantErr != "" {
				g.Expect(err).To(MatchError(c.wantErr))
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(comp.Sizes).To(Equal(c.want))
		})
	}
}

func TestDefaultComposition(t *testing.T) {
	s := &spec.Spec{
		Application: spec.Application{
			Programs: map[string]spec.Program{
				"web": {
					Key: "web",
					Scales: []spec.Scale{
						{If: `hasTags("staging")`, N: "1"},
						{N: "hw.cores"},
					},
				},
				"worker": {
					Key: "worker",
					Scales: []spec.Scale{
						{If: `hasTags("staging", "worker")`, N: "1"},
						{If: `hasTags("worker")`, N: "2"},
					},
				},
				"shell": {Key: "shell"},
			},
		},
	}

	for _, c := range []struct {
		name string
		tags []string
		want map[string]int
	}{
		{
			name: "no tags",
			want: map[string]int{"web": 8, "worker": 0},
		},
		{
			name: "production",
			tags: []string{"production", "worker"},
			want: map[string]int{"web": 8, "worker": 2},
		},
		{
			name: "staging",
			tags: []string{"staging", "worker"},
			want: map[string]int{"web": 1, "worker": 1},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)

			n := scope.Node{Tags: c.tags, HW: scope.NodeHW{Cores: 8}}
			comp, err := DefaultComposition(n, s)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(comp.Sizes).To(Equal(c.want))
		})
	}
}
