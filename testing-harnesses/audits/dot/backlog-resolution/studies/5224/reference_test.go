package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type rangeCost5224 struct {
	bytes  int64
	chunks int
	whole  bool
}

func recRange5224(rd *RecordsReader, key string, off, n int64) ([]byte, rangeCost5224, error) {
	defer rd.s.beginRead()()
	var c rangeCost5224
	if e := recKeyOK(key); e != nil {
		return nil, c, e
	}
	v, ok, e := rd.row(key)
	if e != nil || !ok {
		if e == nil {
			e = fmt.Errorf("record absent")
		}
		return nil, c, e
	}
	if off < 0 || n < 0 || off > v.length() || n > v.length()-off {
		return nil, c, fmt.Errorf("range bounds")
	}
	if !v.chunked() {
		c.bytes = v.length()
		c.whole = true
		return bytes.Clone(v.inline[off : off+n]), c, nil
	}
	out := make([]byte, n)
	if n == 0 {
		return out, c, nil
	}
	var pos int64
	end := off + n
	for _, k := range v.chunks {
		to := pos + k.n
		if to > off && pos < end {
			b, e := rd.s.casReadH(k.sum, nil, nil)
			if e != nil {
				return nil, c, e
			}
			if int64(len(b)) != k.n || sha256.Sum256(b) != k.sum {
				return nil, c, fmt.Errorf("verified chunk mismatch")
			}
			a, z := max(pos, off), min(to, end)
			copy(out[a-off:z-off], b[a-pos:z-pos])
			c.bytes += k.n
			c.chunks++
		}
		pos = to
		if pos >= end {
			break
		}
	}
	if off == 0 && n == v.length() {
		if sha256.Sum256(out) != v.sha {
			return nil, c, fmt.Errorf("whole value mismatch")
		}
		c.whole = true
	}
	return out, c, nil
}
func TestRecordValueRange5224(t *testing.T) {
	src := os.Getenv("ZS_GO_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := s.root
	r, e := s.RecordsCreate("actual record value range source")
	must(e)
	bodies := map[string][]byte{}
	paths := []string{"bin/gofmt", "pkg/tool/linux_amd64/link", "pkg/tool/linux_amd64/asm", "src/cmd/compile/internal/ssa/rewriteAMD64.go", "src/internal/trace/traceviewer/static/trace_viewer_full.html"}
	pinRoot := os.Getenv("ZS_ROOT5224")
	if pinRoot == "" {
		pinRoot = "/tmp/zs-resume"
	}
	pinBytes, e := os.ReadFile(filepath.Join(pinRoot, "studies/5224/out/source.json"))
	must(e)
	var pins []struct {
		Path, SHA256 string
		Bytes        int
	}
	must(json.Unmarshal(pinBytes, &pins))
	if len(pins) != len(paths) {
		t.Fatal("source pins")
	}

	for i, p := range paths {
		b, e := os.ReadFile(filepath.Join(src, filepath.FromSlash(p)))
		must(e)
		if pins[i].Path != p || pins[i].Bytes != len(b) || pins[i].SHA256 != fmt.Sprintf("%x", sha256.Sum256(b)) {
			t.Fatal("actual source pin", p)
		}
		if len(b) > recMaxValue || len(b) <= recInlineMax {
			t.Fatal("source geometry", p, len(b))
		}
		bodies[p] = b
	}
	bodies["inline"] = []byte("inline-value")
	bodies["empty"] = []byte{}
	batch := &RecordBatch{Expect: r.Gen}
	keys := make([]string, 0, len(bodies))
	for k := range bodies {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: bodies[k]})
	}
	v, e := s.RecordsCommit(r.ID, batch)
	must(e)
	r = v.Root
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	must(e)
	for _, k := range paths {
		b := bodies[k]
		value, ok, e := rd.row(k)
		must(e)
		if !ok || len(value.chunks) < 2 {
			t.Fatal("multi chunk", k, len(value.chunks))
		}
		size := int64(len(b))
		boundary := value.chunks[0].n
		qs := [][2]int64{{0, 4096}, {size / 2, 4096}, {size - 4096, 4096}, {boundary - 7, 17}, {size / 3, 65536}, {size, 0}, {0, size}}
		for _, q := range qs {
			off, n := q[0], q[1]
			if off < 0 || n > size-off {
				t.Fatal("fixture range")
			}
			var stock, selectCost rangeCost5224
			var alloc [2][]uint64
			var times [2][]time.Duration
			for i := 0; i < 4; i++ {
				for j := 0; j < 2; j++ {
					arm := (i + j) % 2
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var got []byte
					if arm == 0 {
						whole, ok, e := rd.Get(k)
						must(e)
						if !ok {
							t.Fatal("missing")
						}
						got = bytes.Clone(whole[off : off+n])
						stock = rangeCost5224{size, len(value.chunks), true}
					} else {
						var e error
						got, selectCost, e = recRange5224(rd, k, off, n)
						must(e)
					}
					times[arm] = append(times[arm], time.Since(start))
					runtime.ReadMemStats(&z)
					alloc[arm] = append(alloc[arm], z.TotalAlloc-a.TotalAlloc)
					if !bytes.Equal(got, b[off:off+n]) {
						t.Fatal("exact source", k, q)
					}
				}
			}
			for j := 0; j < 2; j++ {
				slices.Sort(alloc[j])
				slices.Sort(times[j])
			}
			if selectCost.whole != (off == 0 && n == size) {
				t.Fatal("proof scope")
			}
			t.Logf("actual %s size=%d off=%d n=%d stock_bytes=%d selected_bytes=%d stock_chunks=%d selected_chunks=%d stock_alloc=%d selected_alloc=%d stock_wall=%s selected_wall=%s exact=true", k, size, off, n, stock.bytes, selectCost.bytes, stock.chunks, selectCost.chunks, alloc[0][2], alloc[1][2], times[0][2], times[1][2])
		}
	}
	for _, k := range []string{"inline", "empty"} {
		b := bodies[k]
		v, c, e := recRange5224(rd, k, 0, int64(len(b)))
		must(e)
		if !bytes.Equal(v, b) || !c.whole {
			t.Fatal("inline exact")
		}
	}
	for _, q := range [][2]int64{{-1, 1}, {0, -1}, {int64(len(bodies[paths[0]])) + 1, 0}, {int64(len(bodies[paths[0]])), 1}} {
		if _, _, e = recRange5224(rd, paths[0], q[0], q[1]); e == nil {
			t.Fatal("bad range", q)
		}
	}
	if _, _, e = recRange5224(rd, "not-present", 0, 0); e == nil {
		t.Fatal("missing")
	}
	// New native generation does not change pinned old range.
	changed := []byte("new")
	_, e = s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: paths[0], Value: changed}}})
	must(e)
	old, _, e := recRange5224(rd, paths[0], 100, 4096)
	must(e)
	if !bytes.Equal(old, bodies[paths[0]][100:4196]) {
		t.Fatal("old pin")
	}
	must(rd.Close())
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	rd, e = s.RecordsOpen(r.ID, r.Gen)
	must(e)
	defer rd.Close()
	old, _, e = recRange5224(rd, paths[0], 100, 4096)
	must(e)
	if !bytes.Equal(old, bodies[paths[0]][100:4196]) {
		t.Fatal("old reopen")
	}
}
