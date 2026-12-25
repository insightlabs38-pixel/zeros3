package main

// Exact owner test helper declarations extracted from zeros3_b10_test.go.
import (
	"strings"
	"testing"
)

func (l *authLab) verifyRepaired(stage string) {
	l.t.Helper()
	t := l.t.(*testing.T)
	res, err := l.s.Verify(true)
	mustOK(t, err)
	if res.OK() {
		return
	}
	if !agWanted {
		t.Fatalf("%s: deep verify issues %v", stage, res.Issues)
	}
	for _, is := range res.Issues {
		if is.Subject != "authority groups" || !strings.HasPrefix(is.Detail, "group ") || !strings.Contains(is.Detail, " bytes ") {
			t.Fatalf("%s: verify issue %+v beyond retained group damage", stage, is)
		}
	}
	if _, err := l.s.agUngroup(); err != nil {
		t.Fatalf("%s: groups -disable: %v", stage, err)
	}
	mustOK(t, l.s.ensureFeature(agFeature))
	if _, err := l.s.agCompact(true); err != nil {
		t.Fatalf("%s: groups -enable: %v", stage, err)
	}
	l.close()
	l.open()
	if n := b9LegacyFiles(t, l.s); n != 0 || len(b9Groups(t, l.dir)) == 0 {
		t.Fatalf("%s: rebuilt groups: %d record files, %d groups", stage, n, len(b9Groups(t, l.dir)))
	}
	l.exact(stage + " (groups rebuilt)")
	l.verifyOK(stage + " (groups rebuilt)")
}

func mustOKTB(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
