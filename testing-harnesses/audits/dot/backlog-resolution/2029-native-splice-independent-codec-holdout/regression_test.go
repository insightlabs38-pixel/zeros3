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

type countSpliceBody2029 struct {
	r     io.ReaderAt
	n     int64
	calls int
}

func (c *countSpliceBody2029) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.n += int64(n)
	c.calls++
	return n, e
}

type countSpliceSrc2029 struct {
	repSource
	n     int64
	calls int
}

func (c *countSpliceSrc2029) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	n, e := c.repSource.ReadAt(id, p, off)
	c.n += int64(n)
	c.calls++
	return n, e
}
func (c *countSpliceSrc2029) DirectVerified(id [32]byte) bool {
	return repAlreadyVerified(c.repSource, id)
}
func TestBacklogNativeSpliceWarmup2029(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	plain, e := os.ReadFile("/tmp/zs-resume/studies/2022/data/newtonsoft.json-13.0.3.dll")
	must(e)
	apk, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-study2023-inputs/loop-2.3.2-release.apk")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(apk)) != "7090577c85180109b218add5faceaf29344666045df51728abbdff219acbc112" {
		t.Fatal("official asset")
	}
	dex, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-study2023-inputs/v2.3.2-classes.dex")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(dex)) != "4c16d6eb32887dfd84e0a4af5b67ba9e222b8379e5b38015e24d42d61a9a3168" {
		t.Fatal("official member")
	}
	cmd := exec.Command("gzip", "-n", "-6", "-c")
	cmd.Stdin = bytes.NewReader(plain)
	gz, e := cmd.Output()
	must(e)
	cmd = exec.Command("zstd", "-q", "-3", "-c")
	cmd.Stdin = bytes.NewReader(dex)
	zstd, e := cmd.Output()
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
			put("actual.apk", apk)
			put("other.zst", zstd)
			put("same.gz", gz)
		} else {
			put("same.gz", gz)
			put("other.zst", zstd)
			put("actual.apk", apk)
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
	for _, p := range []string{"/tmp/zs-resume/studies/1933/data/mixed-v2.parquet", "/tmp/zs-resume/studies/1933/data/null-v1.parquet", "/tmp/zs-resume/studies/1988/data/near-raw.sst"} {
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
					cr := &countSpliceSrc2029{repSource: src}
					pr := s.newManifestReaderAt(dm)
					cb := &countSpliceBody2029{r: pr}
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
						kind = fmt.Sprintf("%s-%d", repKindName(child.Kind), child.Kind)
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
