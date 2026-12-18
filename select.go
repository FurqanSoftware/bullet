package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/FurqanSoftware/bullet/scope"
)

// annotationNodes is the command annotation that says how many nodes a
// command operates on. Commands without it operate on every selected node.
const annotationNodes = "bullet.nodes"

// singleNodeAnnotations marks a command as operating on exactly one node.
var singleNodeAnnotations = map[string]string{annotationNodes: "single"}

// selectScope narrows the scope's nodes by the value of --select. A value of
// selectPrompt prompts with r, except for single-node commands, which prompt
// for one node themselves. Any other value is resolved with SelectNodes, and
// must match exactly one node if single is true.
func selectScope(r *Selector, s scope.Scope, value string, single bool) (scope.Scope, error) {
	if value == selectPrompt {
		if single {
			return s, nil
		}
		return r.Nodes(s)
	}
	nodes, err := SelectNodes(s.Nodes, value)
	if err != nil {
		return s, err
	}
	if single && len(nodes) != 1 {
		return s, fmt.Errorf("needs exactly one node, --select=%s matched %d", value, len(nodes))
	}
	s.Nodes = nodes
	return s, nil
}

// Selector prompts the user to select one or more nodes from a scope.
type Selector struct {
	in  io.Reader
	out io.Writer
}

// NewSelector returns a Selector that prompts on the controlling terminal,
// so that it works when stdin and stdout are redirected.
func NewSelector() *Selector {
	return &Selector{}
}

// terminal returns the reader and writer to prompt on, and a function that
// releases them. It opens the controlling terminal unless in and out are set.
func (r *Selector) terminal() (io.Reader, io.Writer, func(), error) {
	if r.in != nil && r.out != nil {
		return r.in, r.out, func() {}, nil
	}
	in, out, err := openTerminal()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("no terminal to prompt for nodes on: %w", err)
	}
	return in, out, func() {
		in.Close()
		if out != in {
			out.Close()
		}
	}, nil
}

// Node prompts the user to select a single node from the scope.
func (r *Selector) Node(s scope.Scope) (scope.Scope, error) {
	if len(s.Nodes) == 1 {
		return s, nil
	}
	in, out, done, err := r.terminal()
	if err != nil {
		return s, err
	}
	defer done()
	selector := 1
	for i, n := range s.Nodes {
		fmt.Fprintf(out, "%d. %s\n", i+1, n.Label())
	}
	fmt.Fprintf(out, "? [%d] ", selector)
	fmt.Fscanf(in, "%d", &selector)
	if selector < 1 || selector > len(s.Nodes) {
		return s, fmt.Errorf("invalid node number %d, must be between 1 and %d", selector, len(s.Nodes))
	}
	s.Nodes = []scope.Node{s.Nodes[selector-1]}
	return s, nil
}

// Nodes prompts the user to select one or more nodes from the scope.
func (r *Selector) Nodes(s scope.Scope) (scope.Scope, error) {
	if len(s.Nodes) == 1 {
		return s, nil
	}
	in, out, done, err := r.terminal()
	if err != nil {
		return s, err
	}
	defer done()
	selector := fmt.Sprintf("1-%d", len(s.Nodes))
	for i, n := range s.Nodes {
		fmt.Fprintf(out, "%d. %s\n", i+1, n.Label())
	}
	fmt.Fprintf(out, "? [%s] ", selector)
	fmt.Fscanf(in, "%s", &selector)
	s.Nodes, err = SelectNodes(s.Nodes, selector)
	return s, err
}

// SelectNodes returns the nodes matched by items, a comma-separated list of
// node names, 1-based indices and N-M index ranges. Each item is matched
// against node names first. Nodes are returned in the order the items name
// them, without duplicates. It returns an error if an item matches no node.
func SelectNodes(nodes []scope.Node, items string) ([]scope.Node, error) {
	selected := []scope.Node{}
	seen := map[int]bool{}
	add := func(i int) {
		if !seen[i] {
			seen[i] = true
			selected = append(selected, nodes[i])
		}
	}
	for _, item := range strings.Split(items, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			return nil, fmt.Errorf("empty node selector in %q", items)
		}

		named := false
		for i, n := range nodes {
			if nodeName(n) == item {
				add(i)
				named = true
			}
		}
		if named {
			continue
		}

		l, r, err := parseNodeRange(item)
		if err != nil {
			return nil, err
		}
		if l < 1 || r > len(nodes) {
			return nil, fmt.Errorf("invalid node %q, must be a node name or a number between 1 and %d", item, len(nodes))
		}
		for i := l; i <= r; i++ {
			add(i - 1)
		}
	}
	return selected, nil
}

// nodeName returns the name a node is selected by: its name, or its host if
// it has no name.
func nodeName(n scope.Node) string {
	if n.Name != "" {
		return n.Name
	}
	return n.Host
}

// parseNodeRange parses an index "N" or an index range "N-M" into its bounds.
func parseNodeRange(item string) (int, int, error) {
	ls, rs, isRange := strings.Cut(item, "-")
	if !isRange {
		rs = ls
	}
	l, errl := strconv.Atoi(ls)
	r, errr := strconv.Atoi(rs)
	if errl != nil || errr != nil {
		return 0, 0, fmt.Errorf("unknown node %q", item)
	}
	if l > r {
		return 0, 0, fmt.Errorf("invalid node range %q", item)
	}
	return l, r, nil
}
