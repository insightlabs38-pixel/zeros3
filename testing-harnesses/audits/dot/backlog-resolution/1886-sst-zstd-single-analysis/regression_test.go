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

type sstReader1886 struct {
	io.ReaderAt
	trace [][3]int64
}

func (r *sstReader1886) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(p, o)
	r.trace = append(r.trace, [3]int64{o, int64(len(p)), int64(n)})
	return n, e
}

type sstEmit1886 struct {
	Class string
	Id    repSSID
	Bytes int
}
type sstResult1886 struct {
	Recipe    []byte
	Sizes     repSSSizes
	Stats     repSSStats
	Emits     []sstEmit1886
	ReadTrace [][3]int64
}

func TestBacklogNativeSSTOneAnalysis1886(t *testing.T) {
	root := "/tmp/zs-resume/studies/1886/data"
	rb, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var src []struct {
		Name, Codec, SHA256 string
		Bytes               int
	}
	if e = json.Unmarshal(rb, &src); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredSSTLimits()
	fns := []func(io.ReaderAt, int64, repSSOptions, repSSEmit) ([]byte, repSSSizes, repSSStats, error){stockSSEncode1886, repSSEncode}
	for _, r := range src {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, r.Name+".sst"))
			if e != nil || len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("external SST identity")
			}
			for _, form := range []repSSForm{repSSFormBlocks, repSSFormUKV} {
				var want sstResult1886
				for rep := 0; rep < 2; rep++ {
					for j := 0; j < 2; j++ {
						mode := (rep + j) % 2
						rdr := &sstReader1886{ReaderAt: bytes.NewReader(b)}
						store := make(map[repSSID][]byte)
						var em []sstEmit1886
						var m, n runtime.MemStats
						runtime.GC()
						runtime.ReadMemStats(&m)
						now := time.Now()
						opt := repSSOptions{Form: form, Limits: lim}
						recipe, sizes, st, e := fns[mode](rdr, int64(len(b)), opt, func(c string, id repSSID, p []byte) error {
							if sha256.Sum256(p) != id {
								return fmt.Errorf("component identity")
							}
							em = append(em, sstEmit1886{c, id, len(p)})
							if prior, ok := store[id]; ok && !bytes.Equal(prior, p) {
								return fmt.Errorf("component collision")
							}
							store[id] = bytes.Clone(p)
							return nil
						})
						elapsed := time.Since(now)
						runtime.ReadMemStats(&n)
						if e != nil {
							t.Fatalf("form=%d mode=%d %v", form, mode, e)
						}
						if r.Codec == "zstd" && st.CompBlocks[repSSCompZstd] == 0 {
							t.Fatal("no actual Zstd blocks")
						}
						got := sstResult1886{recipe, sizes, st, em, rdr.trace}
						if rep == 0 && j == 0 {
							want = got
						} else if !reflect.DeepEqual(want, got) {
							t.Fatalf("form=%d mode=%d exact recipe/emit/trace mismatch", form, mode)
						}
						get := func(id repSSID) ([]byte, error) {
							p, ok := store[id]
							if !ok {
								return nil, fmt.Errorf("missing component")
							}
							return p, nil
						}
						var restored bytes.Buffer
						if e = repSSDecode(&restored, recipe, get, lim); e != nil || !bytes.Equal(restored.Bytes(), b) {
							t.Fatalf("whole replay %v", e)
						}
						for _, o := range []int64{0, int64(len(b) / 2), int64(len(b) - 1)} {
							var out bytes.Buffer
							length := min(int64(4096), int64(len(b))-o)
							_, e = repSSDecodeRange(&out, recipe, get, o, length, lim)
							if e != nil || !bytes.Equal(out.Bytes(), b[o:o+length]) {
								t.Fatalf("range %v", e)
							}
						}
						t.Logf("form=%d mode=%d rep=%d blocks=%d zstd=%d bytes=%d calls=%d wall=%s alloc=%d", form, mode, rep, st.Blocks, st.CompBlocks[repSSCompZstd], st.DecodedBytes, len(rdr.trace), elapsed, n.TotalAlloc-m.TotalAlloc)
					}
				}
			}
		})
	}
}
