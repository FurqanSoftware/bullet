package main

import (
	"errors"
	"fmt"
	"testing"

	. "github.com/onsi/gomega"
)

func TestExitCode(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
		want int
	}{
		{
			name: "plain error",
			err:  errors.New("boom"),
			want: 1,
		},
		{
			name: "exit code error",
			err:  exitCodeError{err: errors.New("exited"), code: 3},
			want: 3,
		},
		{
			name: "wrapped exit code error",
			err:  fmt.Errorf("run: %w", exitCodeError{err: errors.New("exited"), code: 130}),
			want: 130,
		},
		{
			name: "zero code",
			err:  exitCodeError{err: errors.New("exited"), code: 0},
			want: 1,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(exitCode(c.err)).To(Equal(c.want))
		})
	}
}
