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
	"sort"
	"sync"
	"testing"
)

func TestMA4520SignedTreeRecipePressure(t *testing.T) {
	var mux sync.Mutex
	var lookup map[[32]byte]int64
	var metaBytes, metaReads int64
	repFetchObserver = func(id [32]byte) {
		mux.Lock()
		if n, ok := lookup[id]; ok {
			metaBytes += n
			metaReads++
		}
		mux.Unlock()
	}
	defer func() { repFetchObserver = nil }()
	for _, group := range []int{0, 256} {
		t.Run(fmt.Sprint(group), func(t *testing.T) {
			dir, e := os.MkdirTemp(os.Getenv("MA4520_ROOT"), "signed-tree-")
			ok4494(t, e)
			defer os.RemoveAll(dir)
			s, e := OpenStore(dir)
			ok4494(t, e)
			auth := Credentials{AccessKeyID: "MA4520", SecretAccessKey: "test-only"}
			init := func(s *Store) (*httptest.Server, syncClientConfig) {
				h := httptest.NewServer(NewServer(s, auth, "us-east-1"))
				return h, syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: auth, Region: "us-east-1", HTTPClient: h.Client()}
			}
			h, c := init(s)
			ok4494(t, s.CreateBucket("b"))
			recipes := map[[32]byte]int64{}
			type witness struct {
				b  []byte
				sp []vx4514Span
			}
			files := map[string]witness{}
			for _, name := range []string{"base", "append-tail"} {
				b, e := os.ReadFile(filepath.Join(os.Getenv("MA4518_FIXTURE"), name+".vortex"))
				ok4494(t, e)
				seg, e := vx4514Locator(bytes.NewReader(b), int64(len(b)))
				ok4494(t, e)
				files[name] = witness{b, seg}
				status, p, e := c.signAndDo(t.Context(), http.MethodPut, "/b/"+name+".vortex", b, nil)
				ok4494(t, e)
				if status.StatusCode != 200 {
					t.Fatal("put", status.StatusCode, string(p))
				}
				packed := s.newPackSink(int64(len(b)))
				packed.hold = true
				packed.flushMin = 1
				virtual := map[[32]byte]*repDesc{}
				func() {
					defer packed.Abort()
					leaf := &repObject{Kind: repKindConcat, Size: int64(len(b))}
					add := func(a, z int64) {
						if a == z {
							return
						}
						if a < 0 || z < a || z > int64(len(b)) {
							t.Fatal("frame")
						}
						p := b[a:z]
						id := sha256.Sum256(p)
						ok4494(t, packed.Put(id, p))
						leaf.Members = append(leaf.Members, repMember{Role: repStored, SHA: id, Size: z - a})
					}
					off := int64(0)
					for _, x := range seg {
						add(off, x.Lo)
						for i := x.Lo; i < x.Hi; i += 1024 {
							add(i, min(i+1024, x.Hi))
						}
						off = x.Hi
					}
					add(off, int64(len(b)))
					save := func(r *repObject) [32]byte {
						w, e := r.marshal()
						ok4494(t, e)
						id := sha256.Sum256(w)
						if len(w) <= repDirectMax {
							ok4494(t, packed.Put(id, w))
							recipes[id] = int64(len(w))
							return id
						}
						d := &repDesc{Size: int64(len(w))}
						c := newCDCChunker(bytes.NewReader(w))
						defer c.release()
						for {
							ch, e := c.nextView()
							if e == io.EOF {
								break
							}
							ok4494(t, e)
							x := sha256.Sum256(ch)
							ok4494(t, packed.Put(x, ch))
							recipes[x] = int64(len(ch))
							d.Refs = append(d.Refs, repChunkRef{SHA: x, Len: uint32(len(ch))})
						}
						ok4494(t, d.validate())
						virtual[id] = d
						return id
					}
					ro := leaf
					if group != 0 {
						ro = &repObject{Kind: repKindConcat, Size: leaf.Size}
						var pos int64
						for i := 0; i < len(leaf.Members); i += group {
							child := &repObject{Kind: repKindConcat, Members: leaf.Members[i:min(i+group, len(leaf.Members))]}
							for _, p := range child.Members {
								child.Size += p.Size
							}
							id := save(child)
							expect := sha256.Sum256(b[pos : pos+child.Size])
							pos += child.Size
							ro.Members = append(ro.Members, repMember{Role: repDerived, Size: child.Size, SHA: expect, Child: id})
						}
						if pos != int64(len(b)) {
							t.Fatal("tree coverage")
						}
					}
					id := save(ro)
					ok4494(t, packed.Flush())
					_, m, e := s.HeadObject("b", name+".vortex")
					ok4494(t, e)
					root := &repRoot{ManifestUUID: m.ManifestUUID, ObjSHA: sha256.Sum256(b), ObjSize: int64(len(b)), Rep: id, Descs: virtual}
					ok4494(t, s.publishRepRoot(root))
				}()
			}
			h.Close()
			ok4494(t, s.Close())
			s, e = OpenStore(dir)
			ok4494(t, e)
			defer s.Close()
			s.setRepMode(repModePrefer)
			s.SetWindowCache(0)
			h, c = init(s)
			defer h.Close()
			names := []string{"base", "append-tail"}
			sort.Strings(names)
			for _, budget := range []int64{1 << 20, 16 << 20} {
				s.rep.rc.Store(newRepReadCache(budget))
				for pass := 0; pass < 2; pass++ {
					mux.Lock()
					lookup = recipes
					metaBytes, metaReads = 0, 0
					mux.Unlock()
					before, fall := s.rep.rangeReads.Load(), s.rep.fallbacks.Load()
					for i := 0; i < 16; i++ {
						for _, name := range names {
							f := files[name]
							x := f.sp[i*len(f.sp)/16]
							a, n := x.Lo, min(x.Hi-x.Lo, 64)
							st, b, e := c.signAndDo(t.Context(), http.MethodGet, "/b/"+name+".vortex", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a, a+n-1)})
							ok4494(t, e)
							if st.StatusCode != 206 || !bytes.Equal(b, f.b[a:a+n]) {
								t.Fatal("signed native header", name, a, n)
							}
						}
					}
					if s.rep.rangeReads.Load()-before != 32 || s.rep.fallbacks.Load() != fall {
						t.Fatal("native proof", group, pass)
					}
					mux.Lock()
					lookup = nil
					nb, nc := metaBytes, metaReads
					mux.Unlock()
					t.Logf("MA4520 group=%d budget=%d pass=%d signed=32 verified_recipe_bytes=%d verified_recipe_chunks=%d", group, budget, pass, nb, nc)
				}
			}
			proof, e := s.Verify(true)
			ok4494(t, e)
			if !proof.OK() {
				t.Fatal("deep root", proof.Issues)
			}
		})
	}
}
