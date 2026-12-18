package ssh

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"io"
	"net"
	"os/exec"
	"strings"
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

			client := testClient(t)
			stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
			done := make(chan error, 1)
			go func() {
				done <- client.RunIO(c.cmd, c.stdin, &stdout, &stderr)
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

// blockingReader is a reader that never returns.
type blockingReader struct{}

func (blockingReader) Read([]byte) (int, error) {
	select {}
}

// testClient returns a Client connected to an in-process SSH server that runs
// exec requests with sh on the local machine.
func testClient(t *testing.T) *Client {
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
	go func() {
		nc, err := l.Accept()
		if err != nil {
			return
		}
		serveSSH(nc, config)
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

func serveSSH(nc net.Conn, config *ssh.ServerConfig) {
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
		go serveSession(ch, reqs)
	}
}

func serveSession(ch ssh.Channel, reqs <-chan *ssh.Request) {
	defer ch.Close()
	for req := range reqs {
		if req.Type != "exec" {
			req.Reply(false, nil)
			continue
		}
		req.Reply(true, nil)

		cmd := exec.Command("sh", "-c", string(req.Payload[4:]))
		cmd.Stdout = ch
		cmd.Stderr = ch.Stderr()
		stdin, _ := cmd.StdinPipe()
		go func() {
			io.Copy(stdin, ch)
			stdin.Close()
		}()
		status := uint32(0)
		if err := cmd.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				status = uint32(exitErr.ExitCode())
			}
		}
		payload := make([]byte, 4)
		binary.BigEndian.PutUint32(payload, status)
		ch.SendRequest("exit-status", false, payload)
		return
	}
}
