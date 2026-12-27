package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"testing"
	"time"
)

type countSpliceBody2007 struct {
	r     io.ReaderAt
	n     int64
	calls int
}

func (c *countSpliceBody2007) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.n += int64(n)
	c.calls++
	return n, e
}

type countSpliceSrc2007 struct {
	repSource
	n     int64
	calls int
}

func (c *countSpliceSrc2007) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	n, e := c.repSource.ReadAt(id, p, off)
	c.n += int64(n)
	c.calls++
	return n, e
}
func (c *countSpliceSrc2007) DirectVerified(id [32]byte) bool {
	return repAlreadyVerified(c.repSource, id)
}
func TestBacklogNativeSpliceWarmup2007(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	plain, e := os.ReadFile("/tmp/zs-resume/studies/1682/fixtures/multiframe.plain")
	must(e)
	zstd, e := os.ReadFile("/tmp/zs-resume/studies/1682/fixtures/multiframe.zst")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(zstd)) != "fba518cf94d570e564964362446d7e264f2eca9e8199f8f86d3c19b927d7fa79" {
		t.Fatal("actual source")
	}
	cmd := exec.Command("gzip", "-n", "-6", "-c")
	cmd.Stdin = bytes.NewReader(plain)
	gz, e := cmd.Output()
	must(e)
	makeTar := func(reverse bool) []byte {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		put := func(n string, p []byte) {
			must(w.WriteHeader(&tar.Header{Name: n, Mode: 0644, Size: int64(len(p))}))
			_, e := w.Write(p)
			must(e)
		}
		if reverse {
			put("prefix.bin", plain[:12345])
			put("other.zst", zstd)
			put("same.gz", gz)
		} else {
			put("same.gz", gz)
			put("other.zst", zstd)
			put("suffix.bin", plain[12345:54321])
		}
		must(w.Close())
		return b.Bytes()
	}
	a, b := makeTar(false), makeTar(true)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("data"))
	shared := newRepReadCache(96 << 20)
	type fixture struct {
		name string
		body []byte
	}
	fx := []fixture{{"tar-a", a}, {"tar-b", b}}
	for _, p := range []string{"/tmp/zs-resume/studies/1933/data/long-text-v1.parquet", "/tmp/zs-resume/studies/1933/data/null-v1.parquet", "/tmp/zs-resume/studies/1988/data/major-snappy.sst"} {
		x, e := os.ReadFile(p)
		must(e)
		fx = append(fx, fixture{p, x})
	}
	var native, children, pages int
	for _, x := range fx {
		t.Run(x.name, func(t *testing.T) {
			key := fmt.Sprintf("original-%d", native)
			o, e := s.PutObject("data", key, x.body, "", nil)
			must(e)
			m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			must(e)
			var st SpliceStats
			mem := map[[32]byte][]byte{}
			root, canon, e := s.spliceConstruct(m, nil, 0, mem, splOpts{hard: true}, &st)
			if e != nil {
				t.Logf("actual splice refused %s: %v", x.name, e)
				return
			}
			defer canon.close()
			// spliceConstruct is explicitly a planning-overlay builder. First prove that exact overlay,
			// then persist every verified component through ordinary native physical sink for the read study.
			var ids [][32]byte
			var total int64
			for id, v := range mem {
				if sha256.Sum256(v) != id {
					t.Fatal("component identity")
				}
				ids = append(ids, id)
				total += int64(len(v))
			}
			sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
			sink := s.newPackSink(total)
			defer sink.Abort()
			for _, id := range ids {
				must(sink.Put(id, mem[id]))
			}
			must(sink.Flush())
			for _, id := range ids {
				b, e := s.casRead(id)
				must(e)
				if !bytes.Equal(b, mem[id]) {
					t.Fatal("actual physical component")
				}
			}
			native++
			children += st.Children
			pages += st.Pages
			d, e := io.ReadAll(io.NewSectionReader(canon.File, 0, canon.Size))
			must(e)
			if sha256.Sum256(d) != canon.SHA {
				t.Fatal("deep stream proof")
			}
			ob, e := s.PutObject("data", key+"-deep", d, "", nil)
			must(e)
			dm, e := s.readVerifiedManifest(ob.manifestUUID, ob.manifestSHA256)
			must(e)
			source := s.newRepSource(root.Descs, nil)
			defer source.close()
			r := s.newManifestReaderAt(dm)
			defer r.close()
			borrow := func(id [32]byte, n int64) (io.ReaderAt, error) {
				if id != canon.SHA || n != canon.Size {
					return nil, fmt.Errorf("wrong parent body identity")
				}
				return r, nil
			}
			env := &repEnv{Src: source, Limits: repProdLimits, Body: borrow}
			n, sha, e := env.reconstruct(root.Rep, io.Discard)
			must(e)
			if n != int64(len(x.body)) || sha != sha256.Sum256(x.body) {
				t.Fatal("native exact whole")
			}
			c, e := env.open(root.Rep)
			must(e)
			tab, e := splRecipe(c)
			must(e)
			t.Logf("actual name=%s output=%d deep=%d children=%d pages=%d segments=%d", x.name, len(x.body), canon.Size, st.Children, st.Pages, len(tab.segs))
			type req struct {
				sg     splSeg
				off, n int64
				mode   string
			}
			var reqs []req
			count := map[byte]int{}
			for _, sg := range tab.segs {
				if sg.outLen < 4096 || count[sg.kind] >= 3 {
					continue
				}
				count[sg.kind]++
				for i, off := range []int64{sg.out, sg.out + sg.outLen/2, sg.out + sg.outLen - 4096} {
					l := min(int64(4096), sg.out+sg.outLen-off)
					reqs = append(reqs, req{sg, off, l, fmt.Sprint(i)})
				}
			}
			for _, q := range reqs {
				for repeat := 0; repeat < 2; repeat++ {
					src := s.newRepSource(root.Descs, nil)
					cr := &countSpliceSrc2007{repSource: src}
					pr := s.newManifestReaderAt(dm)
					cb := &countSpliceBody2007{r: pr}
					cache := shared
					if repeat == 0 {
						cache = newRepReadCache(96 << 20)
					}
					en := &repEnv{Src: cr, Limits: repProdLimits, Cache: cache, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
						if id != canon.SHA || n != canon.Size {
							return nil, fmt.Errorf("wrong resolved parent")
						}
						return cb, nil
					}}
					cc, e := en.open(root.Rep)
					must(e)
					cr.n = 0
					cr.calls = 0
					var out bytes.Buffer
					var m1, m2 runtime.MemStats
					runtime.ReadMemStats(&m1)
					start := time.Now()
					must(spliceReadRange(cc, q.off, q.n, &out))
					dt := time.Since(start)
					runtime.ReadMemStats(&m2)
					pr.close()
					src.close()
					if !bytes.Equal(out.Bytes(), x.body[q.off:q.off+q.n]) {
						t.Fatal("native exact range")
					}
					pred := q.n
					kind := "copy"
					sg := q.sg
					if sg.kind == splPage {
						pred = sg.plainLen
						kind = "page"
					} else if sg.kind == splRep {
						child, e := env.load(c.Rep.Members[sg.member].Child, c.depth+1, c.path)
						must(e)
						co := rgReplayCost[rgReplayOf(child.Kind)]
						lo, hi := q.off-sg.out, q.off+q.n-sg.out
						pa, pb := lo*sg.plainLen/sg.outLen, (hi*sg.plainLen+sg.outLen-1)/sg.outLen
						pred = min(sg.plainLen, pb+64<<10) - max(0, pa-co.Warm)
						kind = repKindName(child.Kind)
					}
					t.Logf("kind=%s pos=%s warm=%t out=%d predicted=%d body=%d bodycalls=%d metadata=%d metacalls=%d alloc=%d elapsed=%v", kind, q.mode, repeat == 1, q.n, pred, cb.n, cb.calls, cr.n, cr.calls, m2.TotalAlloc-m1.TotalAlloc, dt)
				}
			}
		})
	}
	if native < 2 || children < 2 || pages == 0 {
		t.Fatal("missing actual nested and page coverage", native, children, pages)
	}
}
