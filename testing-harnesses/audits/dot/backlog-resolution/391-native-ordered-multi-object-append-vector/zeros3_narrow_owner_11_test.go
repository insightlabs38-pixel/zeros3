package main

// Exact owner test helper declarations extracted from zeros3_g1_test.go.
import (
	"testing"
)

func g1Retired(t *testing.T, l *authLab) (retired, live map[[32]byte]bool) {
	t.Helper()
	retired, live = map[[32]byte]bool{}, authComponentSet(t, l.s)
	for k := range l.want {
		man := l.man(k)
		sha, _ := decodeHexSHA256(man.ObjectSHA256)
		rec, _ := l.s.authLoad(sha)
		for _, c := range man.Chunks {
			sum, _ := decodeHexSHA256(c.SHA256)
			if rec != nil && (rec.Form == authFormDelta || rec.Form == authFormRep) {
				retired[sum] = true
			} else {
				live[sum] = true
			}
		}
	}
	for sum := range live {
		delete(retired, sum)
	}
	return retired, live
}
