package main

import (
	"os"
	"testing"

	. "github.com/onsi/gomega"
)

func TestLoadConfiguration(t *testing.T) {
	t.Setenv("BULLET_HOSTS", "192.168.0.9")
	t.Chdir(t.TempDir())
	if err := os.WriteFile("Bulletcfg.staging", []byte("port: 2222\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RootCmd.ParseFlags(nil); err != nil {
		t.Fatal(err)
	}
	prev := flagConfig
	t.Cleanup(func() { flagConfig = prev })

	t.Run("existing file", func(t *testing.T) {
		g := NewWithT(t)
		flagConfig = "staging"
		c, err := loadConfiguration(RootCmd)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(c.Port).To(Equal(2222))
		g.Expect(c.Hosts).To(Equal("192.168.0.9"))
	})

	t.Run("missing file", func(t *testing.T) {
		g := NewWithT(t)
		flagConfig = "stagign"
		_, err := loadConfiguration(RootCmd)
		g.Expect(err).To(MatchError(ContainSubstring("Bulletcfg.stagign")))
	})

	t.Run("no config flag", func(t *testing.T) {
		g := NewWithT(t)
		flagConfig = ""
		c, err := loadConfiguration(RootCmd)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(c.Hosts).To(Equal("192.168.0.9"))
	})
}
