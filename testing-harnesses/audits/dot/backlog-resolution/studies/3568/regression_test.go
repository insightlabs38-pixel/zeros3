package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type squashCalCount3568 struct {
	r io.ReaderAt
	n int64
}

func (c *squashCalCount3568) ReadAt(p []byte, o int64) (int, error) {
	n, e := c.r.ReadAt(p, o)
	c.n += int64(n)
	return n, e
}
func TestBacklogNativeSquashCacheCalibration3568(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	type item struct {
		path string
		size int64
		sum  [32]byte
		frag uint32
	}
	type result struct {
		Wall        time.Duration
		Read, Cache int64
	}
	for _, name := range []string{"orig-gzip4k", "orig-gzip128k", "orig-zstd128k"} {
		root, e := s.VolumeImportFile(filepath.Join(base, "zs-squashfs3511", name+"-a.sqfs"), VolumeGeometry{volDefaultBlock, volDefaultFanout})
		must(e)
		reader, e := s.VolumeOpenReader(root.Volume, root.Gen)
		must(e)
		v, e := OpenSquashFS(reader, reader.Size(), 0, 0)
		must(e)
		var all, one []item
		seen := map[uint32]bool{}
		for i := 0; i < 1200; i++ {
			p := fmt.Sprintf("/many/entry-%04d.txt", i)
			n, e := v.Lookup(p)
			must(e)
			if n.frag == 0xffffffff {
				continue
			}
			b, e := os.ReadFile(filepath.Join(base, "zs-erofs3448/source", p[1:]))
			must(e)
			x := item{p, n.Size, sha256.Sum256(b), n.frag}
			all = append(all, x)
			if !seen[n.frag] {
				seen[n.frag] = true
				one = append(one, x)
			}
		}
		must(reader.Close())
		arm := func(items []item, cache, prepared bool) result {
			r, e := s.VolumeOpenReader(root.Volume, root.Gen)
			must(e)
			defer r.Close()
			c := &squashCalCount3568{r: r}
			v, e := OpenSquashFS(c, r.Size(), 0, 0)
			must(e)
			if cache {
				v.owner = r
			}
			var files []*SquashFSFile
			if prepared {
				for _, x := range items {
					f, e := v.OpenFile(x.path)
					must(e)
					files = append(files, f)
				}
			}
			c.n = 0
			beg := time.Now()
			var buf []byte
			for i, x := range items {
				var f *SquashFSFile
				if prepared {
					f = files[i]
				} else {
					f, e = v.OpenFile(x.path)
					must(e)
				}
				if int64(cap(buf)) < x.size {
					buf = make([]byte, x.size)
				} else {
					buf = buf[:x.size]
				}
				n, e := f.ReadAt(buf, 0)
				must(e)
				if int64(n) != x.size || sha256.Sum256(buf) != x.sum {
					t.Fatal("actual file SHA")
				}
			}
			out := result{time.Since(beg), c.n, v.fragmentBytes}
			if out.Cache > 1<<20 || !cache && out.Cache != 0 {
				t.Fatal("cache bound", out)
			}
			return out
		}
		for _, mode := range []struct {
			name     string
			items    []item
			prepared bool
		}{{"integrated", all, false}, {"prepared-fragments", all, true}, {"one-hit", one, true}} {
			var raw, cached []result
			for rep := 0; rep < 5; rep++ {
				if rep%2 == 0 {
					raw = append(raw, arm(mode.items, false, mode.prepared))
					cached = append(cached, arm(mode.items, true, mode.prepared))
				} else {
					cached = append(cached, arm(mode.items, true, mode.prepared))
					raw = append(raw, arm(mode.items, false, mode.prepared))
				}
			}
			for i := range raw {
				if mode.name != "one-hit" && cached[i].Read >= raw[i].Read {
					t.Fatal("actual repeated physical fragment bytes", name, mode.name, raw[i], cached[i])
				}
			}
			t.Logf("actual %s %s files=%d raw=%+v cached=%+v", name, mode.name, len(mode.items), raw, cached)
		}
	}
}
