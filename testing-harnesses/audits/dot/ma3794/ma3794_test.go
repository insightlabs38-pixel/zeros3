package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var ma3794Split bool

func TestMA3794ExePublishMemory(t *testing.T) {
	defer func() { ma3794Split = false }()
	native, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "compile"))
	mustOK(t, e)
	if len(native) < 4<<20 {
		t.Fatal("native compiler fixture too small")
	}
	pe := b9GoBinaries(t)["windows"][0]
	for _, fixture := range []struct {
		name string
		raw  []byte
	}{{"native-compiler", native}, {"windows-go", pe}} {
		t.Run(fixture.name, func(t *testing.T) {
			data := fixture.raw
			key := "fixture.exe"
			l := newAuthLab(t)
			l.put(key, data)
			rawSHA := sha256.Sum256(data)
			t.Logf("MA3794 fixture name=%s size=%d sha=%x", fixture.name, len(data), rawSHA)
			type witness struct {
				rep, body [32]byte
				size      int64
				objects   string
			}
			var want *witness
			rounds := 5
			if testRace {
				rounds = 1
			}
			for r := 0; r < rounds; r++ {
				arms := []int{0, 1, 2}
				if r%2 != 0 {
					arms = []int{2, 1, 0}
				}
				for _, a := range arms {
					ma3794Split = a == 1
					mem := map[[32]byte][]byte{}
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					root, c, e := l.s.repConstructCanon(l.man(key), bytes.NewReader(data), 0, mem, true)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					mustOK(t, e)
					if c == nil {
						t.Fatal("Go executable normalization did not build a canonical body")
					}
					var ids []string
					for id, data := range mem {
						if id != sha256.Sum256(data) {
							t.Fatal("representation component id differs")
						}
						ids = append(ids, fmt.Sprintf("%x", id))
					}
					slices.Sort(ids)
					v := witness{root.Rep, c.SHA, c.Size, strings.Join(ids, ":")}
					if want == nil {
						want = &v
					}
					if *want != v {
						t.Fatal("separate writes changed canonical identity or components")
					}
					info, e := c.File.Stat()
					mustOK(t, e)
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(c.File, 0, c.Size))
					mustOK(t, e)
					if n != c.Size || info.Size() != c.Size || !bytes.Equal(h.Sum(nil), c.SHA[:]) {
						t.Fatal("canonical bytes and identity disagree")
					}
					src := l.s.newRepSource(root.Descs, nil)
					src.mem = mem
					env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes), Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
						if id != c.SHA || size != c.Size {
							return nil, errRepMissing
						}
						return c.File, nil
					}}
					call, e := env.open(root.Rep)
					mustOK(t, e)
					if call.Rep.Kind != repKindExe {
						t.Fatal("actual executable recipe not constructed")
					}
					n, sum, e := env.reconstruct(root.Rep, io.Discard)
					mustOK(t, e)
					src.close()
					c.close()
					if n != int64(len(data)) || sum != rawSHA {
						t.Fatal("full original executable is not exact")
					}
					t.Logf("MA3794 price family=%s r=%d arm=%d ns=%d alloc=%d objects=%d body=%d", fixture.name, r, a, ns, y.TotalAlloc-x.TotalAlloc, len(ids), v.size)
				}
			}
			t.Log("MA3794 exact: canonical body and components unchanged, original full digest verified")
		})
	}
}
