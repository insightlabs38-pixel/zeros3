//go:build f38lab

package main

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"os"
	"sync"
	"testing"
)

// TestF38PinZstdReplayRace: at the pin, concurrent range reads of one SST representation with zstd blocks,
// each with its own freshly parsed recipe (no shared cache), to show whether the shared predefined FSE tables race.
func TestF38PinZstdReplayRace(t *testing.T) {
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	mustOK(t, err)
	var fs []repLabCodecFixture
	mustOK(t, json.Unmarshal(raw, &fs))
	l := newRepLab(t, repModePrefer)
	defer l.close()
	for _, f := range fs {
		l.put(f.Name, f.Input)
		entry, _ := l.manifest(f.Name)
		root, err := l.s.loadRepRoot(entry.manifestUUID)
		if err != nil || root == nil {
			continue
		}
		size := int64(len(f.Input))
		var wg sync.WaitGroup
		for g := 0; g < 4; g++ {
			wg.Add(1)
			go func(seed int64) {
				defer wg.Done()
				env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits}
				c, err := env.open(root.Rep)
				if err != nil || c.Rep.Kind != repKindSST {
					return
				}
				rr := rand.New(rand.NewSource(seed))
				for i := 0; i < 16; i++ {
					off := rr.Int63n(size)
					n := min(size-off, 1+rr.Int63n(5000))
					b, _, err := repSCReadSSTRange(c, off, n)
					if err != nil || !bytes.Equal(b, f.Input[off:off+n]) {
						t.Errorf("%s: %v", f.Name, err)
						return
					}
				}
			}(int64(g))
		}
		wg.Wait()
	}
}
