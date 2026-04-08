package scan_test

import (
	"testing"

	"github.com/tal/mdns-survey/internal/scan"
)

func TestParsePortSpec(t *testing.T) {
	t.Parallel()
	f, err := scan.ParsePortSpec("1-10")
	if err != nil {
		t.Fatal(err)
	}
	if !f.Allow(5) || f.Allow(11) {
		t.Fatalf("range mismatch")
	}
	f2, err := scan.ParsePortSpec("80,443")
	if err != nil {
		t.Fatal(err)
	}
	if !f2.Allow(80) || f2.Allow(8080) {
		t.Fatal()
	}
	f3, err := scan.ParsePortSpec("")
	if err != nil || !f3.Allow(1) {
		t.Fatal()
	}
}
