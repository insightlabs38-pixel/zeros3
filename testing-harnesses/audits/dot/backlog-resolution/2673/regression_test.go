package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogSparseResidualPrograms2673(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780"
	old, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	current, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	type pair struct {
		name       string
		a, b       []byte
		controlled bool
	}
	pairs := []pair{{"actual-engine-source", old[:4<<20], current[:4<<20], false}}
	for _, name := range []string{"gofmt", "link"} {
		sub := "bin"
		if name == "link" {
			sub = "pkg/tool/linux_amd64"
		}
		a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/toolchain/go", sub, name))
		must(e)
		b, e := os.ReadFile(filepath.Join(root, "zs-go128rc1/go", sub, name))
		must(e)
		pairs = append(pairs, pair{"actual-" + name, a[:min(len(a), 4<<20)], b[:min(len(b), 4<<20)], false})
	}
	a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/resume0216/ma3820/tmp/input-blobs.pack"))
	must(e)
	b, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/resume0216/ma3820/tmp/full.pack"))
	must(e)
	pairs = append(pairs, pair{"actual-Git-pack", a, b, false})
	a = bytes.Clone(current[:2<<20])
	b = bytes.Clone(a)
	for i := 32; i < len(b)-4; i += 257 {
		b[i] ^= 1
		b[i+1] ^= 2
	}
	pairs = append(pairs, pair{"controlled-diagonal", a, b, true})
	for _, c := range pairs {
		t.Run(c.name, func(t *testing.T) {
			bs, ts := sha256.Sum256(c.a), sha256.Sum256(c.b)
			t.Logf("original input SHA=%x/%x bytes=%d/%d controlled=%t", bs, ts, len(c.a), len(c.b), c.controlled)
			index, e := dwDcoreBuildIndex([][]byte{c.a}, dwDcoreDefaultParams())
			must(e)
			ops := xdFromDw(index.Match(c.b))
			blob, refs, e := xdEncodeOpsPol([]xdSrc{{sha: bs, data: c.a}}, ops, c.b, ts, xdEncOpts{span: 128 << 10, program: 128 << 10, coding: true, resid: true, demote: true})
			must(e)
			h, more, e := xdParseHeader(blob)
			must(e)
			if more {
				t.Fatal("incomplete native envelope")
			}
			var native []*xdProg
			var stockBytes, altBytes int64
			var resFrames, selected, operations, residuals int
			for i, f := range h.frames {
				p, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
				must(e)
				if p == nil {
					continue
				}
				q := p.compactResidual()
				n := 0
				for _, x := range p.res {
					if x != xdNoData {
						n++
					}
				}
				native = append(native, p)
				stockBytes += p.size()
				altBytes += q.size()
				operations += len(p.rel)
				residuals += n
				if n > 0 {
					resFrames++
				}
				if q != p {
					selected++
					if q.size() >= p.size() || len(q.res) >= len(q.rel) || !xdProgSame(p, q) {
						t.Fatal("native compact charge or opcode")
					}
					for j := range p.rel {
						t1, n1, b1, o1, d1 := p.op(j)
						t2, n2, b2, o2, d2 := q.op(j)
						if t1 != t2 || n1 != n2 || b1 != b2 || o1 != o2 || (d1 == nil) != (d2 == nil) || !bytes.Equal(d1, d2) {
							t.Fatal("exact native compact opcode", i, j)
						}
					}
				}
			}
			if len(native) == 0 {
				t.Fatal("no actual frames")
			}
			cache := newXDProgCache(4 << 20)
			for rep := 0; rep < 3; rep++ {
				for i, p := range native {
					k := xdProgKey{prog: ts, frame: int32(i)}
					actual, e := cache.load(k, true, func() (*xdProg, error) { return p, nil })
					must(e)
					if !xdProgSame(p, actual) {
						t.Fatal("actual cache returned wrong program")
					}
				}
			}
			compactCount := 0
			for _, entry := range cache.m {
				p := entry.p
				if p.res != nil && len(p.res) != len(p.rel) {
					compactCount++
				}
			}
			if selected > 0 && compactCount == 0 {
				t.Fatal("actual native cache admitted no compact frames")
			}
			st := cache.stats()
			t.Logf("actual frames=%d residual frames=%d compact native frames=%d operations=%d residual ops=%d stock charge=%d candidate=%d actual resident=%d cache entries=%d compact resident=%d hits=%d misses=%d evictions=%d", len(native), resFrames, selected, operations, residuals, stockBytes, altBytes, st.Bytes, st.Entries, compactCount, st.Hits, st.Misses, st.Evictions)
			if c.name == "actual-gofmt" || c.name == "actual-link" {
				store, e := OpenStore(t.TempDir())
				must(e)
				defer store.Close()
				must(store.CreateBucket("fixture"))
				_, e = store.PutObject("fixture", "base", c.a, "", nil)
				must(e)
				_, e = store.PutObject("fixture", "target", c.b, "", nil)
				must(e)
				_, bm, e := store.HeadObject("fixture", "base")
				must(e)
				must(store.authEnsurePin(&authObj{sha: bs, man: bm, bucket: "fixture", key: "base"}))
				pieces, e := store.authWritePieces(t.Context(), blob)
				must(e)
				rec := &authRecord{SHA: ts, Size: int64(len(c.b)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
				_, _, e = store.authProve(rec, 4)
				must(e)
				must(store.authPublish(rec))
				store.SetWindowCache(0)
				cred := Credentials{AccessKeyID: "LOCAL2673", SecretAccessKey: "OwnedSparseProgramFixture"}
				srv := httptest.NewServer(NewServer(store, cred, "us-east-1"))
				defer srv.Close()
				cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
				path := syncObjectPath("fixture", "target")
				for rep := 0; rep < 3; rep++ {
					r, body, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
					must(e)
					if r.StatusCode != 200 || !bytes.Equal(body, c.b) {
						t.Fatal("signed actual whole")
					}
				}
				for _, f := range h.frames {
					off := min(f.tpos, int64(len(c.b)-4096))
					r, body, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)})
					must(e)
					if r.StatusCode != 206 || !bytes.Equal(body, c.b[off:off+4096]) {
						t.Fatal("signed actual range")
					}
				}
				nativeCompact := 0
				for _, entry := range store.xdprogs.m {
					p := entry.p
					if p.res != nil && len(p.res) != len(p.rel) {
						nativeCompact++
					}
				}
				if selected > 0 && nativeCompact == 0 {
					t.Fatal("actual serving did not admit compact residual frames")
				}
				v, e := store.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				t.Logf("actual signed native whole/range cache compact resident=%d stats=%+v", nativeCompact, store.xdprogs.stats())
			}
		})
	}
}
