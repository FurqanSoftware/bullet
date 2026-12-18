package ssh

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path"
	"time"

	"github.com/FurqanSoftware/pog"
	"github.com/avast/retry-go"
	"github.com/mattn/go-tty"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// Client wraps an SSH connection with retry and timeout support.
type Client struct {
	Client  *ssh.Client
	retries int
	timeout time.Duration
}

// Dial connects to the SSH server at addr using the given identity key and options.
func Dial(addr, identity string, opts ...Option) (*Client, error) {
	c := Client{}
	for _, o := range opts {
		o.Apply(&c)
	}
	keyPaths := []string{}
	if identity != "" {
		keyPaths = append(keyPaths, identity)
	}
	keyPaths = append(keyPaths, os.ExpandEnv("$HOME/.ssh/id_rsa"))

	err := retry.Do(func() (err error) {
		c.Client, err = ssh.Dial("tcp", addr, &ssh.ClientConfig{
			User: "root",
			Auth: []ssh.AuthMethod{
				ssh.PublicKeysCallback(publicKeys(keyPaths)),
			},
			HostKeyCallback: ssh.InsecureIgnoreHostKey(),
			Timeout:         c.timeout,
		})
		return
	},
		retry.Attempts(uint(c.retries+1)),
		retry.OnRetry(func(n uint, err error) {
			pog.Debugf(".. Retrying")
		}))
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Run executes a command on the remote server. If echo is true, stdout and stderr are forwarded.
func (c Client) Run(cmd string, echo bool) error {
	sess, err := c.Client.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()

	if echo {
		sess.Stdout = os.Stdout
		sess.Stderr = os.Stderr
	}
	return sess.Run(cmd)
}

// RunPTY executes a command with a pseudo-terminal for interactive use.
func (c Client) RunPTY(cmd string, echo bool) error {
	sess, err := c.Client.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()

	tty, err := tty.Open()
	if err != nil {
		return err
	}
	defer tty.Close()

	restore, err := tty.Raw()
	if err != nil {
		return err
	}
	defer restore()

	modes := ssh.TerminalModes{
		ssh.ECHO:          0,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if echo {
		modes[ssh.ECHO] = 1
	}

	w, h, err := tty.Size()
	if err != nil {
		return err
	}

	err = sess.RequestPty("xterm", h, w, modes)
	if err != nil {
		return err
	}

	sizeCh := tty.SIGWINCH()
	doneCh := make(chan struct{})
	go func() {
		for {
			select {
			case size := <-sizeCh:
				sess.WindowChange(size.H, size.W)
			case <-doneCh:
				return
			}
		}
	}()
	defer close(doneCh)

	sess.Stdin = tty.Input()
	sess.Stdout = tty.Output()
	sess.Stderr = tty.Output()
	return sess.Run(cmd)
}

// RunStdio executes a command without a pseudo-terminal, connecting its
// stdin, stdout and stderr to those of the local process.
func (c Client) RunStdio(cmd string) error {
	return c.RunIO(cmd, os.Stdin, os.Stdout, os.Stderr)
}

// RunIO executes a command without a pseudo-terminal, copying stdin to the
// command's stdin and its stdout and stderr to the given writers. The
// command's stdin is closed when stdin reaches EOF. RunIO returns when the
// command exits, even if stdin has not reached EOF.
func (c Client) RunIO(cmd string, stdin io.Reader, stdout, stderr io.Writer) error {
	sess, err := c.Client.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()

	sess.Stdin = stdin
	sess.Stdout = stdout
	sess.Stderr = stderr
	return sess.Run(cmd)
}

// Output executes a command and returns its stdout output.
func (c Client) Output(cmd string) ([]byte, error) {
	sess, err := c.Client.NewSession()
	if err != nil {
		return nil, err
	}
	defer sess.Close()

	return sess.Output(cmd)
}

// Push uploads a file to the remote server via SCP, reporting progress on chstatus.
func (c Client) Push(name string, mode os.FileMode, size int64, r io.Reader, chstatus chan PushStatus) error {
	sess, err := c.Client.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()

	w, err := sess.StdinPipe()
	if err != nil {
		return err
	}
	wb := bufio.NewWriter(w)
	go func() {
		wt := writeTracker{w: wb, size: size, ch: chstatus}
		defer wt.Stop()
		defer w.Close()
		fmt.Fprintf(wb, "C%#o %d %s\n", mode, size, path.Base(name))
		wb.Flush()
		io.Copy(&wt, r)
		wb.Flush()
		fmt.Fprint(w, "\x00")
		wb.Flush()
	}()

	sess.Stdout = os.Stdout
	sess.Stderr = os.Stderr
	return sess.Run(fmt.Sprintf("scp -t %s", name))
}

// Forward sets up local-to-remote port forwarding over the SSH connection.
func (c Client) Forward(local, remote int) error {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", local))
	if err != nil {
		return err
	}

	pog.Infof("Listening on :%d", local)
	pog.SetStatus(pogForward(0))
	deltaCh := make(chan int)
	go func() {
		n := 0
		for d := range deltaCh {
			n += d
			pog.SetStatus(pogForward(n))
		}
	}()

	for {
		conn, err := l.Accept()
		if err != nil {
			return err
		}
		deltaCh <- 1
		go func() {
			c.forwardConnect(conn, remote)
			deltaCh <- -1
		}()
	}
}

func (c Client) forwardConnect(conn net.Conn, remote int) {
	defer conn.Close()

	sess, err := c.Client.Dial("tcp", fmt.Sprintf("localhost:%d", remote))
	if err != nil {
		log.Println("dial:", err)
		return
	}
	defer sess.Close()

	// Wait for either direction to finish, then close both ends.
	done := make(chan struct{}, 2)
	go func() {
		c.forwardPump(conn, sess)
		done <- struct{}{}
	}()
	go func() {
		c.forwardPump(sess, conn)
		done <- struct{}{}
	}()
	<-done
}

func (c Client) forwardPump(w io.Writer, r io.Reader) {
	_, err := io.Copy(w, r)
	if err != nil && !errors.Is(err, net.ErrClosed) {
		log.Println("pump:", err)
	}
}

func publicKeys(paths []string) func() ([]ssh.Signer, error) {
	return func() ([]ssh.Signer, error) {
		signers := []ssh.Signer{}
		for _, path := range paths {
			key, err := os.ReadFile(path)
			if err != nil {
				pog.Debugf("Skipping key %s: %v", path, err)
				continue
			}

			signer, err := ssh.ParsePrivateKey(key)
			if err != nil {
				pog.Debugf("Skipping key %s: %v", path, err)
				continue
			}
			signers = append(signers, signer)
		}
		signers = append(signers, agentSigners()...)
		return signers, nil
	}
}

func agentSigners() []ssh.Signer {
	sock := os.Getenv("SSH_AUTH_SOCK")
	if sock == "" {
		return nil
	}
	conn, err := net.Dial("unix", sock)
	if err != nil {
		pog.Debugf("Skipping SSH agent at %s: %v", sock, err)
		return nil
	}
	signers, err := agent.NewClient(conn).Signers()
	if err != nil {
		pog.Debugf("Skipping SSH agent: %v", err)
		return nil
	}
	return signers
}
