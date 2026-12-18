package main

import (
	"testing"

	"github.com/FurqanSoftware/bullet/scope"
	. "github.com/onsi/gomega"
)

func TestSelectCompletions(t *testing.T) {
	nodes := []scope.Node{
		{Name: "web-1", Host: "192.168.0.3"},
		{Name: "web-2", Host: "192.168.0.4"},
		{Host: "192.168.0.5"},
		{Name: "web-1", Host: "192.168.0.6"},
	}

	for _, c := range []struct {
		name       string
		toComplete string
		want       []string
	}{
		{
			name:       "empty",
			toComplete: "",
			want:       []string{"web-1", "web-2", "192.168.0.5"},
		},
		{
			name:       "partial name",
			toComplete: "web",
			want:       []string{"web-1", "web-2"},
		},
		{
			name:       "after a comma, without chosen names",
			toComplete: "web-1,",
			want:       []string{"web-1,web-2", "web-1,192.168.0.5"},
		},
		{
			name:       "after an index",
			toComplete: "3,web",
			want:       []string{"3,web-1", "3,web-2"},
		},
		{
			name:       "no match",
			toComplete: "db",
			want:       []string{},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(selectCompletions(nodes, c.toComplete)).To(Equal(c.want))
		})
	}
}
