package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA426ReadLocalDecoderCache(t *testing.T) {
	raw := gf2TarFixture(t, false)
	base := gf2GzipFixture(t, raw, 6, 16<<10, "base")
	target := gf2GzipFixture(t, raw, 6, 16<<10, "target")
	for _, mode := range []string{"token-copy", "distance-corrected"} {
		t.Run(mode, func(t *testing.T) {
			objects := map[[32]byte][]byte{}
			put := func(b []byte) [32]byte {
				id := sha256.Sum256(b)
				objects[id] = bytes.Clone(b)
				return id
			}
			var source []repMember
			for start := 0; start < len(base); start += 8192 {
				b := base[start:min(len(base), start+8192)]
				source = append(source, repMember{Role: repStored, SHA: put(b), Size: int64(len(b))})
			}
			encoded, _, stats := gf7Compile(t, base, target, mode, source, put)
			p, e := parseDeflateTranslate(encoded)
			if e != nil {
				t.Fatal(e)
			}
			if stats.PlannedBlocks < 2 {
				t.Fatal("fixture has insufficient translation", stats)
			}
			fetch := func(h [32]byte) ([]byte, error) {
				if b, ok := objects[h]; ok {
					return b, nil
				}
				return nil, fmt.Errorf("missing fixture component")
			}
			old := func(i, n int) ([]byte, int64, error) { return p.ma426OldRead(nil, i, n, len(encoded), fetch) }
			now := func(i, n int) ([]byte, int64, error) { return p.read(i, n, len(encoded), fetch) }
			for _, v := range []bool{false, true, true, false, false, true} {
				run := old
				if v {
					run = now
				}
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				got, work, e := run(0, len(target))
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if e != nil || !bytes.Equal(got, target) {
					t.Fatal("whole output", e)
				}
				t.Logf("MA426 mode %s operation_cache %t frames %d source_tables %d whole_work_B %d whole_alloc_B %d elapsed_us %d",
					mode, v, len(p.index.Frames), len(p.index.SourceTables), work, b.TotalAlloc-a.TotalAlloc, elapsed.Microseconds())
			}
			for i := range 32 {
				a := (len(target) - 4096) * i / 31
				if a < 0 {
					a = 0
				}
				n := min(4096, len(target)-a)
				x, u, e := old(a, n)
				y, v, f := now(a, n)
				if e != nil || f != nil || u != v || !bytes.Equal(x, y) || !bytes.Equal(y, target[a:a+n]) {
					t.Fatal("range or I/O work differs", e, f, i)
				}
			}
		})
	}
}
