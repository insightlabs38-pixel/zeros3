package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeNumcoreSelectiveAnchors1896(t *testing.T) {
	ctx := context.Background()
	opt := ncNumcoreDecOpts{Workers: 2, CacheBytes: 65536}
	dir := os.Getenv("ZS_DOT_NUMCORE1858")
	if dir == "" {
		dir = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data"
	}
	type fixture struct {
		name   string
		raw    []byte
		layout *ncNumcoreLayout
	}
	var fixtures []fixture
	for _, name := range []string{"bert.safetensors", "llama.safetensors", "t5.safetensors"} {
		raw, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		l, e := authZN7Layout(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		fixtures = append(fixtures, fixture{name, raw, l})
	}
	for _, model := range []struct{ name, sha string }{
		{"deepseek-v3.1-tiny.safetensors", "5d0260eb708d0e3cd43e4b374eb0df160a0032948f72bbec48782bd7aae59e1e"},
		{"deepseek-v3-797.safetensors", "13cc050b5806e2718d01551302a49cabed2e156c822700679f44f6b5fad50fef"},
	} {
		raw, e := os.ReadFile(filepath.Join("/tmp/zs-resume/studies/1872/data", model.name))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != model.sha {
			t.Fatal("actual publisher model identity")
		}
		l, e := authZN7Layout(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		fixtures = append(fixtures, fixture{model.name, raw, l})
	}
	for _, nt := range []int{63, 64, 65, 255, 256, 257, 1262, 4096} {
		rng := rand.New(rand.NewSource(int64(nt)))
		l := &ncNumcoreLayout{}
		pos := int64(32)
		for i := 0; i < nt; i++ {
			// Many short opaque tensors, skewed lengths, irregular gaps, empty tensors.
			if i%5 == 0 {
				pos += int64(rng.Intn(31))
			}
			n := int64(24 + rng.Intn(180))
			if i%17 == 0 {
				n = 0
			}
			if i%101 == 0 {
				n = 2048
			}
			l.T = append(l.T, ncNumcoreTensor{DT: ncNumcoreDRaw, Off: pos, Len: n})
			pos += n
		}
		l.Size = pos + 57
		raw := make([]byte, l.Size)
		_, _ = rng.Read(raw)
		fixtures = append(fixtures, fixture{fmt.Sprintf("shape-%d", nt), raw, l})
	}
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			var buf bytes.Buffer
			_, e := ncNumcoreEncode(ctx, &buf, bytes.NewReader(f.raw), f.layout, nil, nil, nil, ncNumcoreEncOpts{Window: 16384, Workers: 2})
			if e != nil {
				t.Fatal(e)
			}
			o, e := ncNumcoreOpenObject(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			if e != nil {
				t.Fatal(e)
			}
			wantAnchors := 0
			if len(o.T) >= ncNumcoreFileMinTensors {
				wantAnchors = (len(o.T) - 1) / ncNumcoreFileStride
			}
			if len(o.fileAnchors) != wantAnchors {
				t.Fatalf("anchors %d want %d", len(o.fileAnchors), wantAnchors)
			}
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					candidate := (pair+j)%2 == 1
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for i := 0; i < 8; i++ {
						var parsed *ncNumcoreObject
						var e error
						if candidate {
							parsed, e = ncNumcoreOpenObject(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
						} else {
							parsed, e = stockNumcoreOpen1858(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
						}
						if e != nil || parsed.FileSHA != o.FileSHA || parsed.FileLen != o.FileLen || len(parsed.T) != len(o.T) {
							t.Fatalf("open mismatch %v", e)
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("open fixture=%s tensors=%d pair=%d candidate=%t time=%v alloc=%d", f.name, len(o.T), pair, candidate, elapsed, b.TotalAlloc-a.TotalAlloc)
				}
			}
			var decoded bytes.Buffer
			if _, e = o.DecodeTo(ctx, &decoded, nil, opt); e != nil || !bytes.Equal(decoded.Bytes(), f.raw) {
				t.Fatalf("whole replay %v", e)
			}
			rng := rand.New(rand.NewSource(1858))
			type span struct{ off, n int64 }
			var ranges []span
			add := func(off, n int64) {
				if off >= 0 && off <= o.FileLen && n >= 0 && n <= o.FileLen-off {
					ranges = append(ranges, span{off, n})
				}
			}
			add(0, 1)
			add(o.FileLen, 0)
			add(o.FileLen-1, 1)
			add(0, o.FileLen)
			for _, anchor := range o.fileAnchors {
				for _, off := range []int64{anchor.end - 1, anchor.end, anchor.end + 1} {
					add(off, min(int64(19), o.FileLen-off))
					add(off, 0)
				}
			}
			for i := 0; i < 128; i++ {
				off := rng.Int63n(o.FileLen)
				add(off, min(int64(1+rng.Intn(4096)), o.FileLen-off))
			}
			for _, q := range ranges {
				got, st, e := o.ReadRange(ctx, q.off, q.n, nil, opt)
				old, ost, oe := o.stockReadRange1858(ctx, q.off, q.n, nil, opt)
				if e != nil || oe != nil || st != ost || !bytes.Equal(got, old) || !bytes.Equal(got, f.raw[q.off:q.off+q.n]) {
					t.Fatalf("range %v native %v %v stats %v %v", q, e, oe, st, ost)
				}
			}
			// Late 1-byte and 4KiB requests; actual decoder, not pure scan model.
			for _, n := range []int64{1, 4096} {
				if n >= o.FileLen/8 {
					continue
				}
				qs := make([]int64, 64)
				for i := range qs {
					qs[i] = o.FileLen*3/4 + rng.Int63n(o.FileLen/4-n)
				}
				for pair := 0; pair < 3; pair++ {
					for j := 0; j < 2; j++ {
						native := (pair+j)%2 == 1
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						h := sha256.New()
						for _, off := range qs {
							var got []byte
							var e error
							if native {
								got, _, e = o.ReadRange(ctx, off, n, nil, opt)
							} else {
								got, _, e = o.stockReadRange1858(ctx, off, n, nil, opt)
							}
							if e != nil || !bytes.Equal(got, f.raw[off:off+n]) {
								t.Fatalf("panel %v", e)
							}
							h.Write(got)
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						t.Logf("fixture=%s tensors=%d anchors=%d packedSHA=%x n=%d pair=%d candidate=%t time=%v alloc=%d digest=%x", f.name, len(o.T), len(o.fileAnchors), sha256.Sum256(buf.Bytes()), n, pair, native, elapsed, b.TotalAlloc-a.TotalAlloc, h.Sum(nil))
					}
				}
			}
		})
	}
}
