package main

import (
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/FurqanSoftware/bullet/scope"
	. "github.com/onsi/gomega"
)

func TestSelectorNode(t *testing.T) {
	for _, c := range []struct {
		nodes []scope.Node
		in    string
		want  scope.Node
	}{
		{
			nodes: nodesAlpha,
			in:    "1\n",
			want:  nodesAlpha[0],
		},
		{
			nodes: nodesAlpha,
			in:    "2\n",
			want:  nodesAlpha[1],
		},
		{
			nodes: nodesAlpha,
			in:    "3\n",
			want:  nodesAlpha[2],
		},
	} {
		t.Run("", func(t *testing.T) {
			g := NewWithT(t)

			stdinr, stdinw := io.Pipe()
			stdoutr, stdoutw := io.Pipe()

			r := Selector{
				in:  stdinr,
				out: stdoutw,
			}

			wg := sync.WaitGroup{}
			wg.Add(2)
			go func() {
				defer wg.Done()
				io.ReadAll(stdoutr)
			}()
			go func() {
				defer wg.Done()
				io.WriteString(stdinw, c.in)
			}()

			s, err := r.Node(scope.Scope{
				Nodes: c.nodes,
			})
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(s.Nodes).To(HaveLen(1))
			g.Expect(s.Nodes[0]).To(Equal(c.want))

			stdoutw.Close()

			wg.Wait()
		})
	}
}

func TestSelectorNodes(t *testing.T) {
	for _, c := range []struct {
		nodes []scope.Node
		in    string
		want  []scope.Node
	}{
		{
			nodes: nodesAlpha,
			in:    "1\n",
			want:  []scope.Node{nodesAlpha[0]},
		},
		{
			nodes: nodesAlpha,
			in:    "1-2\n",
			want:  []scope.Node{nodesAlpha[0], nodesAlpha[1]},
		},
		{
			nodes: nodesAlpha,
			in:    "1,3\n",
			want:  []scope.Node{nodesAlpha[0], nodesAlpha[2]},
		},
	} {
		t.Run("", func(t *testing.T) {
			g := NewWithT(t)

			stdinr, stdinw := io.Pipe()
			stdoutr, stdoutw := io.Pipe()

			r := Selector{
				in:  stdinr,
				out: stdoutw,
			}

			wg := sync.WaitGroup{}
			wg.Add(2)
			go func() {
				defer wg.Done()
				io.ReadAll(stdoutr)
			}()
			go func() {
				defer wg.Done()
				io.WriteString(stdinw, c.in)
			}()

			s, err := r.Nodes(scope.Scope{
				Nodes: c.nodes,
			})
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(s.Nodes).To(Equal(c.want))

			stdoutw.Close()

			wg.Wait()
		})
	}
}

func TestSelectNodes(t *testing.T) {
	nodes := []scope.Node{
		{Name: "web-1", Host: "192.168.0.3"},
		{Name: "web-2", Host: "192.168.0.4"},
		{Host: "192.168.0.5"},
		{Name: "2", Host: "192.168.0.6"},
		{Name: "web-1", Host: "192.168.0.7"},
	}

	for _, c := range []struct {
		name    string
		items   string
		want    []scope.Node
		wantErr string
	}{
		{
			name:  "name",
			items: "web-2",
			want:  []scope.Node{nodes[1]},
		},
		{
			name:  "host when name is empty",
			items: "192.168.0.5",
			want:  []scope.Node{nodes[2]},
		},
		{
			name:  "duplicate name selects all",
			items: "web-1",
			want:  []scope.Node{nodes[0], nodes[4]},
		},
		{
			name:  "name before index",
			items: "2",
			want:  []scope.Node{nodes[3]},
		},
		{
			name:  "index",
			items: "3",
			want:  []scope.Node{nodes[2]},
		},
		{
			name:  "range",
			items: "3-4",
			want:  []scope.Node{nodes[2], nodes[3]},
		},
		{
			name:  "mixed, in given order",
			items: "web-2, 1",
			want:  []scope.Node{nodes[1], nodes[0]},
		},
		{
			name:  "without duplicates",
			items: "1-2,web-1",
			want:  []scope.Node{nodes[0], nodes[1], nodes[4]},
		},
		{
			name:    "unknown name",
			items:   "web-9",
			wantErr: `unknown node "web-9"`,
		},
		{
			name:    "index out of bounds",
			items:   "6",
			wantErr: `invalid node "6", must be a node name or a number between 1 and 5`,
		},
		{
			name:    "reversed range",
			items:   "4-3",
			wantErr: `invalid node range "4-3"`,
		},
		{
			name:    "empty item",
			items:   "1,,3",
			wantErr: `empty node selector in "1,,3"`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)

			got, err := SelectNodes(nodes, c.items)
			if c.wantErr != "" {
				g.Expect(err).To(MatchError(c.wantErr))
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(got).To(Equal(c.want))
		})
	}
}

func TestSelectScope(t *testing.T) {
	for _, c := range []struct {
		name    string
		value   string
		single  bool
		answer  string
		want    []scope.Node
		wantErr string
	}{
		{
			name:  "value, multi-node",
			value: "1,3",
			want:  []scope.Node{nodesAlpha[0], nodesAlpha[2]},
		},
		{
			name:   "value matching one node, single-node",
			value:  "2",
			single: true,
			want:   []scope.Node{nodesAlpha[1]},
		},
		{
			name:    "value matching several nodes, single-node",
			value:   "1-2",
			single:  true,
			wantErr: "needs exactly one node, --select=1-2 matched 2",
		},
		{
			name:   "prompt, multi-node",
			value:  selectPrompt,
			answer: "2-3\n",
			want:   []scope.Node{nodesAlpha[1], nodesAlpha[2]},
		},
		{
			name:   "prompt, single-node, leaves the prompt to the command",
			value:  selectPrompt,
			single: true,
			answer: "2-3\n",
			want:   nodesAlpha,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)

			r := &Selector{
				in:  strings.NewReader(c.answer),
				out: io.Discard,
			}
			s, err := selectScope(r, scope.Scope{Nodes: nodesAlpha}, c.value, c.single)
			if c.wantErr != "" {
				g.Expect(err).To(MatchError(c.wantErr))
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(s.Nodes).To(Equal(c.want))
		})
	}
}

var (
	nodesAlpha = []scope.Node{
		{
			Name: "alpha-192.168.0.3",
			Host: "alpha-192.168.0.3",
			Port: 22,
		},
		{
			Name: "alpha-192.168.0.4",
			Host: "alpha-192.168.0.4",
			Port: 22,
		},
		{
			Name: "alpha-192.168.0.5",
			Host: "alpha-192.168.0.5",
			Port: 22,
		},
	}
)
