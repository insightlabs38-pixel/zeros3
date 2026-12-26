package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type ggTrace1884 struct {
	io.ReaderAt
	trace [][3]int64
}

func (r *ggTrace1884) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(p, o)
	r.trace = append(r.trace, [3]int64{o, int64(len(p)), int64(n)})
	return n, e
}
func TestBacklogNativeGGUFMetadataStrings1884(t *testing.T) {
	root := "/tmp/zs-resume/studies/1883/data"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var models []struct {
		Model, Prefix string
		Size          int64
		PrefixSHA256  string `json:"prefix_sha256"`
	}
	if e = json.Unmarshal(raw, &models); e != nil {
		t.Fatal(e)
	}
	for _, r := range models {
		b, e := os.ReadFile(filepath.Join(root, r.Prefix))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != r.PrefixSHA256 {
			t.Fatal("source identity")
		}
		checkGG1884(t, r.Model, bytes.NewReader(b), r.Size)
	}
	for _, p := range []string{"/tmp/zs-resume/studies/1860/data/stories15M.gguf", "/tmp/zs-resume/studies/1860/data/stories15M-q4_0.gguf", "/tmp/zs-resume/studies/1860/data/stories15M-q8_0.gguf"} {
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		checkGG1884(t, filepath.Base(p), f, st.Size())
		f.Close()
	}
}
func checkGG1884(t *testing.T, name string, src io.ReaderAt, size int64) {
	t.Helper()
	lim := repGGLimits{MaxMeta: 64 << 20, MaxTensors: 1 << 16, MaxKV: 1 << 18, MaxString: 1 << 20}
	ref := &ggTrace1884{ReaderAt: src}
	want, e := stockGGParse1884(ref, size, lim)
	if e != nil {
		t.Fatal(e)
	}
	fns := []func(io.ReaderAt, int64, repGGLimits) (*repGGFile, error){stockGGParse1884, repGGParse}
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			mode := (rep + j) % 2
			r := &ggTrace1884{ReaderAt: src}
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			now := time.Now()
			got, e := fns[mode](r, size, lim)
			dt := time.Since(now)
			runtime.ReadMemStats(&b)
			if e != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(r.trace, ref.trace) {
				t.Fatalf("%s exact metadata or read trace %v", name, e)
			}
			t.Logf("%s mode=%d rep=%d metadata=%d tensors=%d calls=%d alloc=%d wall=%s", name, mode, rep, want.InfoEnd, len(want.Tensors), len(r.trace), b.TotalAlloc-a.TotalAlloc, dt)
		}
	}
	// Supply ordinary truncated captures at selected actual metadata boundaries with the original
	// declared size and compare the stock reader's exact read/error decisions.
	for _, n := range []int64{24, 1024, want.InfoEnd / 2, want.InfoEnd - 1} {
		b := make([]byte, n)
		if _, e = src.ReadAt(b, 0); e != nil {
			t.Fatal(e)
		}
		r0 := &ggTrace1884{ReaderAt: bytes.NewReader(b)}
		r1 := &ggTrace1884{ReaderAt: bytes.NewReader(b)}
		a, e0 := fns[0](r0, size, lim)
		c, e1 := fns[1](r1, size, lim)
		if fmt.Sprint(e0) != fmt.Sprint(e1) || !reflect.DeepEqual(a, c) || !reflect.DeepEqual(r0.trace, r1.trace) {
			t.Fatalf("%s truncated %d result mismatch", name, n)
		}
	}
}
