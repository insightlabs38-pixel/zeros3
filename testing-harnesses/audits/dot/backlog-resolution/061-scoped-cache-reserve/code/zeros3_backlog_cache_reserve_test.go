package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogCacheScopedReserve61(t *testing.T) {
	for _, mode := range []string{"oversize", "many-feasible"} {
		t.Run(mode, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "cache")
			if e := os.Mkdir(dir, 0755); e != nil {
				t.Fatal(e)
			}
			mk := func(budget int64) *rgPlanCache {
				return &rgPlanCache{dir: dir, budget: budget, start: time.Now(), used: map[string]bool{}}
			}
			data := make([]byte, 32<<10)
			r := rand.New(rand.NewPCG(610, 1))
			for i := range data {
				data[i] = byte(r.Uint32())
			}
			key := func(i int) [32]byte {
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], uint64(i))
				return sha256.Sum256(b[:])
			}
			seed := mk(32 << 20)
			for i := 0; i < 40; i++ {
				seed.put('P', key(i), data)
			}
			seed.finish(false)
			before := seed.st.Bytes
			if seed.st.Written != 40 || before == 0 {
				t.Fatalf("fixture seed %+v", seed.st)
			}
			old := time.Now().Add(-time.Hour)
			for i := 0; i < 40; i++ {
				if err := os.Chtimes(seed.path('P', key(i)), old, old); err != nil {
					t.Fatal(err)
				}
			}
			c := mk(before)
			for i := 0; i < 2; i++ {
				if b := c.get('P', key(i)); !bytes.Equal(b, data) {
					t.Fatal("known warm entry differs")
				}
			}
			if mode == "oversize" {
				if c.room('P', before+4096) {
					t.Fatal("impossible entry admitted")
				}
			} else {
				for i := 40; i < 140; i++ {
					c.put('P', key(i), data)
				}
				if c.st.Skipped == 0 {
					t.Fatal("fixture never refused")
				}
			}
			c.finish(false)
			retained := 0
			read := mk(before)
			for i := 0; i < 40; i++ {
				if b := read.get('P', key(i)); b != nil {
					if !bytes.Equal(b, data) {
						t.Fatal("retained bytes differ")
					}
					retained++
				}
			}
			// A second scoped pass asks for one legitimate new entry.
			next := mk(before)
			next.put('P', key(500), data)
			next.finish(false)
			t.Logf("mode=%s initial=%d retained=%d skipped=%d evicted=%d after=%d next-written=%d", mode, before, retained, c.st.Skipped, c.st.Evicted, c.st.Bytes, next.st.Written)
		})
	}
}
