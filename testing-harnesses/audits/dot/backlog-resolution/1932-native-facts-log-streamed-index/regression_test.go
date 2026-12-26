package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeFactsLog1932(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var facts []*colFacts
	files := 0
	for _, dir := range []string{"/tmp/zs-resume/studies/1891/data", "/tmp/zs-resume/studies/1924/data", "/tmp/zs-resume/studies/1925/data", "/tmp/zs-resume/studies/1926/data"} {
		paths, e := filepath.Glob(filepath.Join(dir, "*.parquet"))
		ok(e)
		for _, p := range paths {
			b, e := os.ReadFile(p)
			ok(e)
			m, e := pqReadMeta(int64(len(b)), func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b))-n {
					return nil, io.ErrUnexpectedEOF
				}
				return b[off : off+n], nil
			}, 0)
			ok(e)
			ok(m.check())
			leaves := m.selLeaves()
			for _, g := range m.groups {
				for i, c := range g.cols {
					typ := &leaves[i].t
					if typ.class == 0 || !leaves[i].flat {
						continue
					}
					f, e := pqChunkFacts(bufio.NewReaderSize(bytes.NewReader(b[c.off:c.off+c.size]), 64<<10), c.size, c.codec, c.values, typ, true)
					if e != nil {
						continue
					} // unsupported existing decoder, not relaxed
					wire := f.encode()
					z, valid := decodeFacts(wire)
					if !valid || !bytes.Equal(z.encode(), wire) {
						t.Fatal("actual facts wire")
					}
					facts = append(facts, f)
				}
			}
			files++
		}
	}
	if files < 15 || len(facts) < 40 {
		t.Fatalf("insufficient actual decoded facts %d/%d", files, len(facts))
	}
	t.Logf("actual physical files=%d decoded column chunks=%d", files, len(facts))
	oldMax := factsLogMax
	defer func() { factsLogMax = oldMax }()
	for _, maxSize := range []int64{2 << 20, 16 << 20} {
		t.Run(fmt.Sprint(maxSize), func(t *testing.T) {
			factsLogMax = maxSize
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			var l factsLog
			keys := map[factsKey][]byte{}
			for j := 0; j < 1<<18; j++ {
				f := facts[j%len(facts)]
				// Controlled repeated real decoded fact body geometry, independently
				// named keys; this is not thousands of distinct actual source columns.
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], uint64(j))
				sum := sha256.Sum256(b[:])
				k := factsKey(sum[:16])
				l.put(s, k, f)
				keys[k] = f.encode()
				if l.gen[1].f != nil && l.gen[0].size >= maxSize*3/4 {
					break
				}
			}
			if l.gen[1].f == nil || l.gen[0].size < 256<<10 {
				t.Fatal("rotation geometry")
			}
			t.Logf("cache geometry gen0=%d gen1=%d entries=%d/%d", l.gen[0].size, l.gen[1].size, len(l.gen[0].at), len(l.gen[1].at))
			// Add a duplicate last key, then an incomplete tail using the same private
			// file; normal lookup still checks the digest and lazy eviction.
			var dup factsKey
			for k := range l.gen[0].at {
				dup = k
				break
			}
			l.put(s, dup, facts[0])
			keys[dup] = facts[0].encode()
			f0 := l.gen[0].f
			size0 := l.gen[0].size
			var tail [21]byte
			binary.LittleEndian.PutUint32(tail[:4], 4000)
			if _, e = f0.WriteAt(tail[:], size0); e != nil {
				t.Fatal(e)
			}
			l.close()
			var stock factsLog
			stock.stockOpen1932(s)
			var sizes [2]int64
			var expected [2]map[factsKey][2]int64
			for j := range stock.gen {
				sizes[j] = stock.gen[j].size
				expected[j] = maps.Clone(stock.gen[j].at)
			}
			stock.close()
			for pair := 0; pair < 5; pair++ {
				for z := 0; z < 2; z++ {
					old := (z+pair)%2 == 0
					var q factsLog
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					if old {
						q.stockOpen1932(s)
					} else {
						q.open(s)
					}
					elapsed := time.Since(now)
					runtime.ReadMemStats(&b)
					for j := range q.gen {
						if q.gen[j].size != sizes[j] || !maps.Equal(q.gen[j].at, expected[j]) {
							t.Fatal("exact index", j)
						}
					}
					q.close()
					t.Logf("limit=%d stock=%t pair=%d wall=%s alloc=%d", maxSize, old, pair, elapsed, b.TotalAlloc-a.TotalAlloc)
				}
			}
			var q factsLog
			q.open(s)
			n := 0
			for k := range expected[0] {
				got := q.get(s, k)
				if got == nil || !bytes.Equal(got.encode(), keys[k]) {
					t.Fatal("actual indexed facts")
				}
				n++
				if n == 80 {
					break
				}
			}
			got := q.get(s, dup)
			if got == nil || !bytes.Equal(got.encode(), keys[dup]) {
				t.Fatal("latest duplicate")
			}
			q.close()
			// Short actual file refusing provisional index (independent claimed snapshot).
			file, e := os.Open(filepath.Join(s.root, rgPlanCacheDir, factsFile))
			ok(e)
			st, e := file.Stat()
			ok(e)
			at, _, e := factsScanIndex(file, st.Size()+4096)
			file.Close()
			if e == nil || at != nil {
				t.Fatal("short snapshot accepted")
			}
			// Shared reader fallback exact.
			ss := &Store{root: s.root, sharedOpen: true}
			var shared factsLog
			shared.open(ss)
			for j := range shared.gen {
				if shared.gen[j].size != sizes[j] || !reflect.DeepEqual(shared.gen[j].at, expected[j]) {
					t.Fatal("shared exact")
				}
			}
			shared.close()
		})
	}
}
