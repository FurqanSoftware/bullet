package docker

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/FurqanSoftware/bullet/spec"
	"github.com/FurqanSoftware/bullet/ssh"
)

// Container represents a Docker container on a remote server.
type Container struct {
	Application spec.Application
	Program     spec.Program
	No          int

	ID     string
	Image  string
	Status string
}

// ListContainersOptions configures ListContainers.
type ListContainersOptions struct {
	DockerPath string
}

// ListContainers lists all containers for a program on the remote server.
func ListContainers(c *ssh.Client, app spec.Application, prog spec.Program, options ListContainersOptions) ([]Container, error) {
	reName, err := regexp.Compile(fmt.Sprintf(`^%s_%s_(\d+)$`, regexp.QuoteMeta(app.Identifier), regexp.QuoteMeta(prog.Key)))
	if err != nil {
		return nil, err
	}

	conts := []Container{}
	b, err := c.Output(fmt.Sprintf("%s ps -a --format '{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}'", options.DockerPath))
	if err != nil {
		return nil, err
	}
	s := string(b)

	lines := strings.Split(s, "\n")
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) != 4 {
			continue
		}
		m := reName.FindStringSubmatch(parts[1])
		if m == nil {
			continue
		}
		no, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		conts = append(conts, Container{
			Application: app,
			Program:     prog,
			No:          no,
			ID:          parts[0],
			Image:       parts[2],
			Status:      parts[3],
		})
	}
	return conts, nil
}

// RestartContainerOptions configures RestartContainer.
type RestartContainerOptions struct {
	DockerPath string
}

// RestartContainer stops and recreates a container instance.
func RestartContainer(c *ssh.Client, app spec.Application, prog spec.Program, no int, options RestartContainerOptions) error {
	name := fmt.Sprintf("%s_%s_%d", app.Identifier, prog.Key, no)
	image := ""
	if prog.Container.Dockerfile != "" {
		image = fmt.Sprintf("%s_%s", app.Identifier, prog.Key)
	} else {
		image = prog.Container.Image
	}

	err := deleteContainer(c, app, prog, options.DockerPath, name)
	if err != nil {
		return err
	}

	return createContainer(c, app, prog, options.DockerPath, image, name, no)
}

// ScaleContainerOptions configures ScaleContainer.
type ScaleContainerOptions struct {
	DockerPath string
}

// ScaleContainer adjusts the number of container instances for a program, returning
// the number of containers created (up) and removed (down).
func ScaleContainer(c *ssh.Client, app spec.Application, prog spec.Program, n int, options ScaleContainerOptions) (up, down int, err error) {
	conts, err := ListContainers(c, app, prog, ListContainersOptions{DockerPath: options.DockerPath})
	if err != nil {
		return
	}
	lastNo := 0
	for _, cont := range conts {
		no := cont.No
		if no > lastNo {
			lastNo = no
		}
	}

	d := len(conts) - n
	for ; d > 0; d-- {
		name := fmt.Sprintf("%s_%s_%d", app.Identifier, prog.Key, lastNo-d+1)
		err = deleteContainer(c, app, prog, options.DockerPath, name)
		if err != nil {
			return
		}
		down++
	}
	for ; d < 0; d++ {
		name := fmt.Sprintf("%s_%s_%d", app.Identifier, prog.Key, lastNo-d)
		image := fmt.Sprintf("%s_%s", app.Identifier, prog.Key)
		err = createContainer(c, app, prog, options.DockerPath, image, name, lastNo-d)
		if err != nil {
			return
		}
		up++
	}

	return
}

// LogContainerOptions configures LogContainer.
type LogContainerOptions struct {
	DockerPath string
	Lines      string
	Since      string
	Follow     bool
	Timestamps bool
}

// LogContainer tails the logs of a container instance.
func LogContainer(c *ssh.Client, app spec.Application, prog spec.Program, no int, options LogContainerOptions) error {
	name := fmt.Sprintf("%s_%s_%d", app.Identifier, prog.Key, no)
	return logContainer(c, options, name)
}

// RunContainerOptions configures RunContainer.
type RunContainerOptions struct {
	DockerPath string
	// TTY allocates a pseudo-terminal for the container.
	TTY bool
}

// RunContainer creates a one-off container attached to the local terminal or
// stdio and removes it after exit, whether or not its command succeeds. If
// the command exits with a non-zero status, the returned error wraps an
// *ssh.ExitError.
func RunContainer(c *ssh.Client, app spec.Application, prog spec.Program, options RunContainerOptions) error {
	name := fmt.Sprintf("%s_%s_0", app.Identifier, prog.Key)
	image := fmt.Sprintf("%s_%s", app.Identifier, prog.Key)

	conts, err := ListContainers(c, app, prog, ListContainersOptions{DockerPath: options.DockerPath})
	if err != nil {
		return err
	}
	if len(conts) > 0 {
		err := deleteContainer(c, app, prog, options.DockerPath, name)
		if err != nil {
			return err
		}
	}

	runErr := createAttachContainer(c, app, prog, options.DockerPath, image, name, options.TTY)

	conts, err = ListContainers(c, app, prog, ListContainersOptions{DockerPath: options.DockerPath})
	if err != nil {
		return errors.Join(runErr, err)
	}
	if len(conts) > 0 {
		err := deleteContainer(c, app, prog, options.DockerPath, name)
		if err != nil {
			return errors.Join(runErr, err)
		}
	}
	return runErr
}

// RunHookContainerOptions configures RunHookContainer.
type RunHookContainerOptions struct {
	DockerPath string
}

// RunHookContainer runs a hook command in a non-interactive one-off container
// using the program's image, streaming its output. It returns an error if the
// command exits with a non-zero status or exceeds the hook's timeout.
func RunHookContainer(c *ssh.Client, app spec.Application, prog spec.Program, hook spec.Hook, options RunHookContainerOptions) error {
	name := fmt.Sprintf("%s_hook_%s", app.Identifier, hook.Key)
	image := fmt.Sprintf("%s_%s", app.Identifier, prog.Key)

	err := deleteContainer(c, app, prog, options.DockerPath, name)
	if err != nil {
		return err
	}

	cmd := []string{options.DockerPath, "run", "--rm"}
	cmd = append(cmd, oneOffArgs(app, prog, name)...)
	cmd = append(
		cmd,
		`--entrypoint=""`,
		image,
		hook.Command,
	)

	if hook.Timeout <= 0 {
		return c.Run(strings.Join(cmd, " "), true)
	}

	done := make(chan error, 1)
	go func() {
		done <- c.Run(strings.Join(cmd, " "), true)
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(hook.Timeout):
		err := deleteContainer(c, app, prog, options.DockerPath, name)
		if err != nil {
			return err
		}
		<-done
		return fmt.Errorf("timed out after %s", hook.Timeout)
	}
}

// SignalContainerOptions configures SignalContainer.
type SignalContainerOptions struct {
	DockerPath string
}

// SignalContainer sends a signal to a running container.
func SignalContainer(c *ssh.Client, app spec.Application, prog spec.Program, no int, signal string, options SignalContainerOptions) error {
	name := fmt.Sprintf("%s_%s_%d", app.Identifier, prog.Key, no)
	return signalContainer(c, app, prog, options.DockerPath, name, signal)
}

// ExecuteContainerOptions configures ExecuteContainer.
type ExecuteContainerOptions struct {
	DockerPath string
}

// ExecuteContainer runs a command inside a running container.
func ExecuteContainer(c *ssh.Client, app spec.Application, prog spec.Program, no int, command string, options ExecuteContainerOptions) error {
	name := fmt.Sprintf("%s_%s_%d", app.Identifier, prog.Key, no)
	return executeContainer(c, app, prog, options.DockerPath, name, command)
}

func createContainer(c *ssh.Client, app spec.Application, prog spec.Program, dockerPath, image, name string, no int) error {
	appDir := fmt.Sprintf("/opt/%s", app.Identifier)

	cmd := []string{
		dockerPath,
		"run",
		"-d",
		"-e", strconv.Quote("BULLET_APPLICATION_NAME=" + app.Name),
		"-e", strconv.Quote("BULLET_APPLICATION_ID=" + app.Identifier),
		"-e", strconv.Quote("BULLET_PROGRAM_KEY=" + prog.Key),
		"-e", strconv.Quote("BULLET_PROGRAM_NAME=" + prog.Name),
		"-e", strconv.Quote("BULLET_INSTANCE_ID=" + name),
		"--env-file", appDir + "/env",
		"--name", name,
	}
	for _, p := range prog.Ports {
		m := strings.SplitN(p, ":", 2)
		if len(m) == 1 {
			m = append(m, m[0])
		}
		h, err := strconv.Atoi(m[0])
		if err != nil {
			return err
		}
		cmd = append(cmd, "-p", fmt.Sprintf("%d:%s", h+no-1, m[1]))
	}
	if prog.User != "" {
		cmd = append(cmd, "--user", prog.User)
	}
	for _, v := range prog.Volumes {
		cmd = append(cmd, "-v", v)
	}
	if prog.Healthcheck != nil {
		cmd = append(
			cmd,
			"--health-cmd", strconv.Quote(prog.Healthcheck.Command),
			"--health-interval", prog.Healthcheck.Interval.String(),
			"--health-timeout", prog.Healthcheck.Timeout.String(),
			"--health-retries", strconv.Itoa(prog.Healthcheck.Retries),
			"--health-start-period", prog.Healthcheck.StartPeriod.String(),
		)
	}
	if prog.Unsafe.NetworkHost {
		cmd = append(cmd, "--network=host")
	}
	for _, u := range prog.Unsafe.Ulimits {
		cmd = append(cmd, "--ulimit", u)
	}

	cmd = append(
		cmd,
		"--log-driver",
		"json-file",
		"--log-opt",
		"max-size=3g",
		"--log-opt",
		`tag="{{.Name}}"`,
		"--restart", "always",
	)

	if prog.Container.ApplicationDir != nil {
		cmd = append(cmd, "-v", strconv.Quote(appDir+"/current:"+*prog.Container.ApplicationDir))
	} else {
		cmd = append(cmd, "-v", appDir+"/current:/"+app.Identifier)
	}

	if prog.Container.WorkingDir != nil {
		cmd = append(cmd, "-w", strconv.Quote(*prog.Container.WorkingDir))
	} else if prog.Container.ApplicationDir != nil {
		cmd = append(cmd, "-w", strconv.Quote(*prog.Container.ApplicationDir))
	} else {
		cmd = append(cmd, "-w", "/"+app.Identifier)
	}

	if prog.Container.Entrypoint != nil {
		cmd = append(
			cmd,
			"--entrypoint", strconv.Quote(*prog.Container.Entrypoint),
		)
	}

	cmd = append(
		cmd,
		image,
		prog.Command,
	)

	return c.Run(strings.Join(cmd, " "), false)
}

func createAttachContainer(c *ssh.Client, app spec.Application, prog spec.Program, dockerPath, image, name string, tty bool) error {
	cmd := []string{dockerPath, "run", "-i"}
	if tty {
		cmd = append(cmd, "-t")
	}
	cmd = append(cmd, oneOffArgs(app, prog, name)...)
	cmd = append(
		cmd,
		`--entrypoint=""`,
		image,
		prog.Command,
	)

	if tty {
		return c.RunPTY(strings.Join(cmd, " "), false)
	}
	return c.RunStdio(strings.Join(cmd, " "))
}

// oneOffArgs returns the docker run arguments shared by one-off containers
// (interactive runs and hooks).
func oneOffArgs(app spec.Application, prog spec.Program, name string) []string {
	appDir := fmt.Sprintf("/opt/%s", app.Identifier)

	cmd := []string{
		"-e", strconv.Quote("BULLET_APPLICATION_NAME=" + app.Name),
		"-e", strconv.Quote("BULLET_APPLICATION_ID=" + app.Identifier),
		"-e", strconv.Quote("BULLET_PROGRAM_KEY=" + prog.Key),
		"-e", strconv.Quote("BULLET_PROGRAM_NAME=" + prog.Name),
		"-e", strconv.Quote("BULLET_INSTANCE_ID=" + name),
		"--env-file", appDir + "/env",
		"--name", name,
	}
	if prog.User != "" {
		cmd = append(cmd, "--user", prog.User)
	}
	for _, v := range prog.Volumes {
		cmd = append(cmd, "-v", v)
	}
	if prog.Unsafe.NetworkHost {
		cmd = append(cmd, "--network=host")
	}
	for _, u := range prog.Unsafe.Ulimits {
		cmd = append(cmd, "--ulimit", u)
	}

	if prog.Container.ApplicationDir != nil {
		cmd = append(cmd, "-v", strconv.Quote(appDir+"/current:"+*prog.Container.ApplicationDir))
	} else {
		cmd = append(cmd, "-v", appDir+"/current:/"+app.Identifier)
	}

	if prog.Container.WorkingDir != nil {
		cmd = append(cmd, "-w", strconv.Quote(*prog.Container.WorkingDir))
	} else if prog.Container.ApplicationDir != nil {
		cmd = append(cmd, "-w", strconv.Quote(*prog.Container.ApplicationDir))
	} else {
		cmd = append(cmd, "-w", "/"+app.Identifier)
	}

	return cmd
}

func deleteContainer(c *ssh.Client, app spec.Application, prog spec.Program, dockerPath, name string) error {
	cmds := []string{
		fmt.Sprintf("%s stop -t 2 %s > /dev/null 2>&1 || true", dockerPath, name),
		fmt.Sprintf("%s rm %s > /dev/null 2>&1 || true", dockerPath, name),
	}
	for _, cmd := range cmds {
		err := c.Run(cmd, false)
		if err != nil {
			return err
		}
	}
	return nil
}

func logContainer(c *ssh.Client, options LogContainerOptions, name string) error {
	cmd := []string{options.DockerPath, "logs"}
	if options.Lines != "" {
		cmd = append(cmd, "--tail", strconv.Quote(options.Lines))
	}
	if options.Since != "" {
		cmd = append(cmd, "--since", strconv.Quote(options.Since))
	}
	if options.Follow {
		cmd = append(cmd, "--follow")
	}
	if options.Timestamps {
		cmd = append(cmd, "--timestamps")
	}
	cmd = append(cmd, name)
	return c.Run(strings.Join(cmd, " "), true)
}

func signalContainer(c *ssh.Client, app spec.Application, prog spec.Program, dockerPath, name string, signal string) error {
	cmd := []string{
		dockerPath,
		"kill",
		"--signal", signal,
		name,
	}
	return c.Run(strings.Join(cmd, " "), false)
}

func executeContainer(c *ssh.Client, app spec.Application, prog spec.Program, dockerPath, name string, command string) error {
	cmd := []string{
		dockerPath,
		"exec",
		name,
		command,
	}
	return c.Run(strings.Join(cmd, " "), false)
}
