package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

type dex259Trace struct {
	r     io.ReaderAt
	h     hash.Hash
	calls int
}

func (t *dex259Trace) ReadAt(p []byte, off int64) (int, error) {
	var b [16]byte
	binary.LittleEndian.PutUint64(b[:], uint64(off))
	binary.LittleEndian.PutUint64(b[8:], uint64(len(p)))
	t.h.Write(b[:])
	t.calls++
	return t.r.ReadAt(p, off)
}

type dex259Result struct {
	rep        *repDXRep
	components [][]byte
	trace      []byte
	calls      int
}

func dex259NativeRun(f *repDXFile, raw []byte, dir string, stock bool) (dex259Result, error) {
	tr := &dex259Trace{r: bytes.NewReader(raw), h: sha256.New()}
	var comps [][]byte
	cfg := repDXStreamConfig{K0: 3, TempDir: dir, Emit: func(p []byte) error { comps = append(comps, bytes.Clone(p)); return nil }}
	var rep *repDXRep
	var e error
	if stock {
		rep, e = repDXEncodeAt259Stock(f, tr, cfg)
	} else {
		rep, e = repDXEncodeAt(f, tr, cfg)
	}
	return dex259Result{rep, comps, tr.h.Sum(nil), tr.calls}, e
}
func TestBacklogDEX259Native(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_DEX77_CORPUS"), "*.dex"))
	if e != nil || len(files) < 4 {
		t.Fatal(e)
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
			if e != nil {
				t.Fatal(e)
			}
			var want *dex259Result
			for rep := 0; rep < 2; rep++ {
				for _, stock := range []bool{rep%2 == 0, rep%2 == 1} {
					dir := t.TempDir()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					got, e := dex259NativeRun(f, raw, dir, stock)
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					if e != nil {
						t.Fatal(e)
					}
					if want == nil {
						want = &got
					} else if !reflect.DeepEqual(*want, got) {
						t.Fatal("exact complete representation, ordered components or source observation")
					}
					out, e := repDXDecode(got.rep.Meta, got.components)
					if e != nil || !bytes.Equal(raw, out) {
						t.Fatal("native source full replay", e)
					}
					t.Logf("family=%s rep=%d stock=%t wall=%s alloc=%d source_calls=%d meta=%x", filepath.Base(path), rep, stock, d, b.TotalAlloc-a.TotalAlloc, got.calls, sha256.Sum256(got.rep.Meta))
				}
			}
			if os.Getenv("ZEROS3_BACKLOG_259_CONCURRENT") == "1" {
				var wg sync.WaitGroup
				for i := 0; i < 2; i++ {
					dir := t.TempDir()
					wg.Add(1)
					go func() {
						defer wg.Done()
						f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
						if e != nil {
							t.Error(e)
							return
						}
						got, e := dex259NativeRun(f, raw, dir, false)
						if e != nil || !reflect.DeepEqual(*want, got) {
							t.Errorf("independent exact encoder %v", e)
						}
					}()
				}
				wg.Wait()
			}
		})
	}
}
