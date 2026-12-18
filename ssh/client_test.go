package ssh

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"io"
	"net"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	"golang.org/x/crypto/ssh"
)

func TestRunIO(t *testing.T) {
	for _, c := range []struct {
		name       string
		cmd        string
		stdin      io.Reader
		wantStdout string
		wantStderr string
		wantExit   int
	}{
		{
			name:       "stdin to stdout until EOF",
			cmd:        "cat",
			stdin:      strings.NewReader("{\"a\":1}\n{\"b\":2}\n"),
			wantStdout: "{\"a\":1}\n{\"b\":2}\n",
		},
		{
			name:       "separate stderr",
			cmd:        "echo out; echo err >&2",
			stdin:      strings.NewReader(""),
			wantStdout: "out\n",
			wantStderr: "err\n",
		},
		{
			name:       "returns when the command exits before stdin ends",
			cmd:        "echo done",
			stdin:      blockingReader{},
			wantStdout: "done\n",
		},
		{
			name:     "exit status",
			cmd:      "exit 3",
			stdin:    strings.NewReader(""),
			wantExit: 3,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)

			client := testClient(t, false)
			stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
			done := make(chan error, 1)
			go func() {
				done <- client.RunIO(context.Background(), c.cmd, c.stdin, &stdout, &stderr)
			}()

			var err error
			g.Eventually(done, 5*time.Second).Should(Receive(&err))
			if c.wantExit != 0 {
				var exitErr *ssh.ExitError
				g.Expect(err).To(BeAssignableToTypeOf(exitErr))
				g.Expect(err.(*ssh.ExitError).ExitStatus()).To(Equal(c.wantExit))
			} else {
				g.Expect(err).NotTo(HaveOccurred())
			}
			g.Expect(stdout.String()).To(Equal(c.wantStdout))
			g.Expect(stderr.String()).To(Equal(c.wantStderr))
		})
	}
}

func TestRunIOInterrupt(t *testing.T) {
	interruptGrace = 2 * time.Second
	t.Cleanup(func() { interruptGrace = 5 * time.Second })

	for _, c := range []struct {
		name        string
		cmd         string
		holdSession bool
		wantStdout  string
		maxWait     time.Duration
	}{
		{
			name:       "command handles the interrupt",
			cmd:        "trap 'kill $!; echo interrupted; exit 0' INT; echo started; sleep 10 >/dev/null 2>&1 & wait",
			wantStdout: "started\ninterrupted\n",
			maxWait:    time.Second,
		},
		{
			name:       "command ignores the interrupt",
			cmd:        "trap '' INT; echo started; sleep 10 >/dev/null 2>&1 & wait; wait",
			wantStdout: "started\n",
			maxWait:    3 * time.Second,
		},
		{
			name:        "command ignores the interrupt, server holds the session open",
			cmd:         "trap '' INT; echo started; sleep 10 >/dev/null 2>&1 & wait; wait",
			holdSession: true,
			wantStdout:  "started\n",
			maxWait:     3 * time.Second,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)

			client := testClient(t, c.holdSession)
			ctx, cancel := context.WithCancel(context.Background())
			stdout := syncBuffer{}
			done := make(chan error, 1)
			go func() {
				done <- client.RunIO(ctx, c.cmd, blockingReader{}, &stdout, io.Discard)
			}()

			g.Eventually(stdout.String, 5*time.Second).Should(Equal("started\n"))
			cancel()
			start := time.Now()

			var err error
			g.Eventually(done, 5*time.Second).Should(Receive(&err))
			g.Expect(err).To(MatchError(ErrInterrupted))
			g.Expect(time.Since(start)).To(BeNumerically("<", c.maxWait))
			g.Expect(stdout.String()).To(Equal(c.wantStdout))
		})
	}
}

// syncBuffer is a bytes.Buffer that is safe for concurrent use.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// blockingReader is a reader that never returns.
type blockingReader struct{}

func (blockingReader) Read([]byte) (int, error) {
	select {}
}

// testClient returns a Client connected to an in-process SSH server that runs
// exec requests with sh on the local machine and delivers INT and TERM
// signal requests to it.
//
// If holdAfterSignal is true, the server stops reading from the connection
// once it has delivered a signal, so it never answers the client closing the
// session. This is how OpenSSH treats a session without a pseudo-terminal
// whose command is still running.
func testClient(t *testing.T, holdAfterSignal bool) *Client {
	t.Helper()

	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(signer)

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	hc := &holdConn{unblock: make(chan struct{})}
	t.Cleanup(func() { close(hc.unblock) })
	go func() {
		nc, err := l.Accept()
		if err != nil {
			return
		}
		hc.Conn = nc
		onSignal := func() {}
		if holdAfterSignal {
			onSignal = func() { hc.held.Store(true) }
		}
		serveSSH(hc, config, onSignal)
	}()

	sc, err := ssh.Dial("tcp", l.Addr().String(), &ssh.ClientConfig{
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sc.Close() })
	return &Client{Client: sc}
}

// holdConn is a net.Conn that, once held is set, discards what it reads and
// blocks until unblock is closed.
type holdConn struct {
	net.Conn
	held    atomic.Bool
	unblock chan struct{}
}

func (c *holdConn) Read(p []byte) (int, error) {
	if !c.held.Load() {
		n, err := c.Conn.Read(p)
		if !c.held.Load() {
			return n, err
		}
	}
	<-c.unblock
	return 0, io.EOF
}

func serveSSH(nc net.Conn, config *ssh.ServerConfig, onSignal func()) {
	_, chans, reqs, err := ssh.NewServerConn(nc, config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nch := range chans {
		ch, reqs, err := nch.Accept()
		if err != nil {
			return
		}
		go serveSession(ch, reqs, onSignal)
	}
}

func serveSession(ch ssh.Channel, reqs <-chan *ssh.Request, onSignal func()) {
	defer ch.Close()

	var req *ssh.Request
	for req = range reqs {
		if req.Type == "exec" {
			break
		}
		req.Reply(false, nil)
	}
	if req == nil {
		return
	}
	req.Reply(true, nil)

	cmd := exec.Command("sh", "-c", string(req.Payload[4:]))
	cmd.Stdout = ch
	cmd.Stderr = ch.Stderr()
	stdin, _ := cmd.StdinPipe()
	if err := cmd.Start(); err != nil {
		return
	}
	go func() {
		io.Copy(stdin, ch)
		stdin.Close()
	}()
	go func() {
		for req := range reqs {
			if req.Type == "signal" {
				switch string(req.Payload[4:]) {
				case "INT":
					cmd.Process.Signal(syscall.SIGINT)
				case "TERM":
					cmd.Process.Signal(syscall.SIGTERM)
				}
				onSignal()
			}
			if req.WantReply {
				req.Reply(false, nil)
			}
		}
	}()

	status := uint32(0)
	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			status = uint32(exitErr.ExitCode())
		}
	}
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, status)
	ch.SendRequest("exit-status", false, payload)
}
