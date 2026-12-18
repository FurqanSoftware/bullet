package ssh

import (
	"os/exec"
	"testing"

	. "github.com/onsi/gomega"
)

func TestQuoteArgs(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{
			name: "plain words",
			args: []string{"./ctl", "action", "--dry-run", "--since=2026-01-01"},
			want: "./ctl action --dry-run --since=2026-01-01",
		},
		{
			name: "special characters",
			args: []string{"echo", "a b", "$HOME", "*", "x;y", ""},
			want: `echo 'a b' '$HOME' '*' 'x;y' ''`,
		},
		{
			name: "single quote",
			args: []string{"it's"},
			want: `'it'\''s'`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(QuoteArgs(c.args)).To(Equal(c.want))
		})
	}
}

// TestQuoteArgsRoundTrip checks that a shell splits the quoted string back
// into the original args.
func TestQuoteArgsRoundTrip(t *testing.T) {
	g := NewWithT(t)

	args := []string{"a b", "$HOME", "it's", "*", "x;y|z", "", "`id`", `"q"`, "new\nline"}
	script := `set -- ` + QuoteArgs(args) + `; for a in "$@"; do printf '%s\0' "$a"; done`
	out, err := exec.Command("sh", "-c", script).Output()
	g.Expect(err).NotTo(HaveOccurred())

	want := ""
	for _, a := range args {
		want += a + "\x00"
	}
	g.Expect(string(out)).To(Equal(want))
}
