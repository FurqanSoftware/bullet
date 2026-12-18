package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/FurqanSoftware/bullet/scope"
)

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
	selected := []scope.Node{}
	selector := fmt.Sprintf("1-%d", len(s.Nodes))
	for i, n := range s.Nodes {
		fmt.Fprintf(out, "%d. %s\n", i+1, n.Label())
	}
	fmt.Fprintf(out, "? [%s] ", selector)
	fmt.Fscanf(in, "%s", &selector)
	ranges := strings.Split(selector, ",")
	for _, r := range ranges {
		if !strings.Contains(r, "-") {
			i, err := strconv.Atoi(r)
			if err != nil {
				return s, err
			}
			if i < 1 || i > len(s.Nodes) {
				return s, fmt.Errorf("invalid node number %d, must be between 1 and %d", i, len(s.Nodes))
			}
			selected = append(selected, s.Nodes[i-1])
		} else {
			parts := strings.SplitN(r, "-", 2)
			l, err := strconv.Atoi(parts[0])
			if err != nil {
				return s, err
			}
			r, err := strconv.Atoi(parts[1])
			if err != nil {
				return s, err
			}
			if l < 1 || r > len(s.Nodes) {
				return s, fmt.Errorf("invalid node range %d-%d, must be between 1 and %d", l, r, len(s.Nodes))
			}
			if l > r {
				continue
			}
			for i := l; i <= r; i++ {
				selected = append(selected, s.Nodes[i-1])
			}
		}
	}
	s.Nodes = selected
	return s, nil
}
