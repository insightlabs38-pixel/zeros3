package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeLargestArrayImport2223(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest struct {
		Logical int64
		SHA256  string
		Files   map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	root := "/tmp/zs-resume/studies/2223"
	b, e := os.ReadFile(root + "/fixture.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	var oldExt []ftExt
	var oldStored int64
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			arm := (j + rep) % 2
			t.Run(fmt.Sprintf("%d-%d", rep, arm), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				peak := before.HeapAlloc
				stop := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(1)
				go func() {
					defer wg.Done()
					tk := time.NewTicker(time.Millisecond)
					defer tk.Stop()
					for {
						select {
						case <-stop:
							return
						case <-tk.C:
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							peak = max(peak, m.HeapAlloc)
						}
					}
				}()
				start := time.Now()
				var r ArrayCommit
				if arm == 0 {
					r, e = s.stockArrayImport2223(context.Background(), root+"/data", "", "")
				} else {
					r, e = s.ArrayImportDir(context.Background(), root+"/data", "", "")
				}
				elapsed := time.Since(start)
				close(stop)
				wg.Wait()
				runtime.ReadMemStats(&after)
				peak = max(peak, after.HeapAlloc)
				must(e)
				ac, e := s.ArrayCheck(r.Tree, r.Generation, "large", true)
				must(e)
				if ac.Damaged != 0 || len(ac.Arrays) != 1 || ac.Arrays[0].Digest != manifest.SHA256 {
					t.Fatal("logical array", ac)
				}
				rd, e := s.FileTreeOpenReader(r.Tree, r.Generation)
				must(e)
				defer rd.Close()
				for name, meta := range manifest.Files {
					f, e := rd.Open(name)
					must(e)
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
					must(e)
					if n != meta.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != meta.SHA256 {
						t.Fatal("physical file", name)
					}
				}
				info, e := rd.Stat("large/c/0")
				must(e)
				ex, e := rd.st.view.extents(info.Ino, 0, info.Size)
				must(e)
				if oldExt == nil {
					oldExt = ex
					oldStored = r.StoredNew
				} else if !reflect.DeepEqual(oldExt, ex) || r.StoredNew != oldStored {
					t.Fatal("native exact physical extent vector", len(oldExt), len(ex), oldStored, r.StoredNew)
				}
				deep, e := s.Verify(true)
				must(e)
				if !deep.OK() {
					t.Fatal(deep.Issues)
				}
				t.Logf("actual arm=%d rep=%d files=%d physical=%d stored_new=%d extents=%d peak_extra=%d alloc=%d wall=%s", arm, rep, r.Files, r.FileBytes, r.StoredNew, len(ex), peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
			})
		}
	}
}

func TestBacklogNativeLargestArrayImportMixed2223(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/2198"
	ctx := context.Background()
	var manifest struct {
		Arrays map[string]struct {
			Logical int64
			SHA256  string
		}
		Files map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	b, e := os.ReadFile(root + "/fixture.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	for rep := 0; rep < 1; rep++ {
		for j := 0; j < 2; j++ {
			arm := (j + rep) % 2
			t.Run(fmt.Sprintf("rep=%d-arm=%d", rep, arm), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				peak := before.HeapAlloc
				stop := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(1)
				go func() {
					defer wg.Done()
					tm := time.NewTicker(2 * time.Millisecond)
					defer tm.Stop()
					for {
						select {
						case <-stop:
							return
						case <-tm.C:
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							peak = max(peak, m.HeapAlloc)
						}
					}
				}()
				start := time.Now()
				var r ArrayCommit
				if arm == 0 {
					r, e = s.stockArrayImport2223(ctx, root+"/data", "", "")
				} else {
					r, e = s.ArrayImportDir(ctx, root+"/data", "", "")
				}
				elapsed := time.Since(start)
				close(stop)
				wg.Wait()
				runtime.ReadMemStats(&after)
				peak = max(peak, after.HeapAlloc)
				must(e)
				check, e := s.ArrayCheck(r.Tree, r.Generation, "", true)
				must(e)
				if check.Damaged != 0 || len(check.Arrays) != len(manifest.Arrays) {
					t.Fatal(check)
				}
				for _, x := range check.Arrays {
					if manifest.Arrays[x.Path].SHA256 != x.Digest {
						t.Fatal("actual logical body mismatch", x)
					}
				}
				rd, e := s.FileTreeOpenReader(r.Tree, r.Generation)
				must(e)
				count := 0
				must(rd.Walk("", func(info FileTreeInfo) error {
					if info.Type != 0 {
						return nil
					}
					w, ok := manifest.Files[info.Path]
					if !ok {
						return fmt.Errorf("unexpected file %s", info.Path)
					}
					f, e := rd.Open(info.Path)
					if e != nil {
						return e
					}
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
					if e != nil || n != w.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != w.SHA256 {
						return fmt.Errorf("physical identity %s", info.Path)
					}
					count++
					return nil
				}))
				rd.Close()
				if count != len(manifest.Files) {
					t.Fatal("file coverage")
				}
				deep, e := s.Verify(true)
				must(e)
				if !deep.OK() {
					t.Fatal(deep.Issues)
				}
				t.Logf("actual arm=%d rep=%d files=%d physical=%d stored_new=%d peak_extra=%d alloc=%d wall=%v", arm, rep, r.Files, r.FileBytes, r.StoredNew, peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
			})
		}
	}
}

func TestBacklogNativeLargestArrayImportReader2223(t *testing.T) {
	data := make([]byte, cdcMaxChunkSize+31)
	for i := range data {
		data[i] = byte(i * 17)
	}
	sink := func(sum [32]byte, b []byte) error {
		if sha256.Sum256(b) != sum {
			return fmt.Errorf("piece identity")
		}
		return nil
	}
	buf := make([]byte, cdcMaxChunkSize)
	old, e := arrayPieces(data, []int64{111, 745}, sink)
	if e != nil {
		t.Fatal(e)
	}
	got, e := arrayHostImportPieces(bytes.NewReader(data), int64(len(data)), []int64{111, 745}, buf, sink)
	if e != nil || !reflect.DeepEqual(old, got) {
		t.Fatal("exact forced reader", e)
	}
	if _, e = arrayHostImportPieces(bytes.NewReader(data[:len(data)-1]), int64(len(data)), nil, buf, sink); e == nil {
		t.Fatal("short source accepted")
	}
}
