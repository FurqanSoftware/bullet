package core

import (
	"fmt"
	"os"

	"github.com/FurqanSoftware/bullet/cfg"
	"github.com/FurqanSoftware/bullet/distro"
	_ "github.com/FurqanSoftware/bullet/distro/ubuntu"
	"github.com/FurqanSoftware/bullet/scope"
	"github.com/FurqanSoftware/bullet/ssh"
	"github.com/FurqanSoftware/pog"
	"github.com/mattn/go-isatty"
)

// Run executes a program as a one-off interactive container. If command is
// not empty, the container runs it instead of the program's command.
func Run(s scope.Scope, g cfg.Configuration, key string, command []string) error {
	pog.SetStatus(pogConnecting(s.Nodes[0]))
	c, err := sshDial(s.Nodes[0], g)
	if err != nil {
		return err
	}
	pog.Infof("Connected to %s", s.Nodes[0].Label())
	pog.SetStatus(nil)

	d, err := distro.New(c)
	if err != nil {
		return err
	}

	prog, ok := s.Spec.Application.Programs[key]
	if !ok {
		return fmt.Errorf("unknown program key %q", key)
	}
	if len(command) > 0 {
		prog.Command = ssh.QuoteArgs(command)
	}

	return d.Run(s.Spec.Application, prog, distro.RunOptions{
		TTY: isatty.IsTerminal(os.Stdin.Fd()) && isatty.IsTerminal(os.Stdout.Fd()),
	})
}
