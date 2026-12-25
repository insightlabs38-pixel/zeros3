package main

// Exact owner test helper declarations extracted from zeros3_b4_test.go.
import (
	"math/rand/v2"
	"testing"
	"time"
)

func b4Body(seed, n int) []byte {
	r := rand.New(rand.NewPCG(uint64(seed), 0xb4))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

func b4Opts() MaintOptions {
	o := defaultMaintOptions()
	o.MaxSourcePacks, o.TargetBytes, o.Wait, o.MaxLivePercent = 0, 1<<20, 20*time.Second, 101
	return o
}

func b4OpenMaint(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	return s
}
