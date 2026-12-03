package buildinfo

import (
	"testing"
)

func TestVersion(t *testing.T) {
	got := Version()
	if got == unknownVersion || got == "" {
		t.Errorf("Version()=%q ,want a real version", got)
	}
}
