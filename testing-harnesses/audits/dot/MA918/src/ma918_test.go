package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

type ma918Row struct{ base, owned, index int64 }

func ma918Cache(c *repReadCache) (map[[32]byte]ma918Row, int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[[32]byte]ma918Row{}
	for id, v := range c.derived {
		p, ok := v.v.(*carRep)
		if !ok {
			continue
		}
		x := int64(unsafe.Sizeof(*p)) + int64(cap(p.refs))*int64(unsafe.Sizeof(carRef{})) + int64(cap(p.prefixes))*int64(unsafe.Sizeof([]byte(nil)))
		x += int64(cap(p.header) + cap(p.hdrExact) + cap(p.padBefore) + cap(p.padAfter) + cap(p.indexBytes))
		for _, p := range p.prefixes {
			x += int64(cap(p))
		}
		for i := range p.refs {
			x += int64(cap(p.refs[i].cid))
		}
		out[id] = ma918Row{base: v.cost, owned: x, index: int64(cap(p.idxMemo))}
	}
	return out, c.cost
}
func TestMA918CARCacheMemory(t *testing.T) {
	l := newAuthLab(t)
	type item struct {
		key  string
		data []byte
		ix   int
	}
	all := []item{}
	for i := 0; i < 24; i++ {
		b := repTestBlocks(768+(i%7)*112, 80+4*(i%3), int64(i)+719)
		a := repTestCARv2(repTestCAR(b), b)
		ix := int(binary.LittleEndian.Uint64(a[carV2PragmaLen+32:]))
		key := fmt.Sprintf("sample-%02d.car", i)
		l.put(key, a)
		root, _, e := l.s.repConstructAt(l.man(key), nil, nil, 0, true)
		mustOK(t, e)
		source := l.s.newRepSource(root.Descs, nil)
		c, e := (&repEnv{Src: source, Limits: repProdLimits}).open(root.Rep)
		mustOK(t, e)
		if c.Rep.Kind != repKindCAR {
			t.Fatal("unexpected format")
		}
		p, e := carOf(c)
		mustOK(t, e)
		if p.indexMode != carIndexDerived {
			t.Fatal("expected derived index")
		}
		source.close()
		sum := sha256.Sum256(a)
		mustOK(t, l.s.authPublish(&authRecord{SHA: sum, Size: int64(len(a)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
		all = append(all, item{key, a, ix})
	}
	cr := Credentials{AccessKeyID: "MA918_LOCAL", SecretAccessKey: "local-fixture-only"}
	sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
	done := make(chan struct{}, 1)
	api := NewServer(l.s, cr, "us-east-1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { api.ServeHTTP(w, r); done <- struct{}{} }))
	defer srv.Close()
	for _, limit := range []int64{2 << 20, 4 << 20} {
		for _, mix := range []bool{false, true} {
			for round := range 5 {
				for j := range 4 {
					arm := (round + j) % 4
					ma918Mode.Store(int64(arm))
					cache := newRepReadCache(limit)
					l.s.rep.rc.Store(cache)
					tailTime, bodyTime := []int64{}, []int64{}
					before := l.s.rep.rangeReads.Load()
					for k := range 3 {
						for p := range all {
							id := (p*5 + 4*k) % len(all)
							a := all[id]
							tail := mix && id%3 == 0
							lo := 133
							if tail {
								lo = a.ix + 7
							}
							const n = 1024
							now := time.Now()
							res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/"+a.key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+n-1)})
							b, e := io.ReadAll(res.Body)
							res.Body.Close()
							<-done
							mustOK(t, e)
							ns := time.Since(now).Nanoseconds()
							if res.StatusCode != 206 || res.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", lo, lo+n-1, len(a.data)) || !bytes.Equal(b, a.data[lo:lo+n]) {
								t.Fatal("signed representation range differs")
							}
							if k > 0 {
								if tail {
									tailTime = append(tailTime, ns)
								} else {
									bodyTime = append(bodyTime, ns)
								}
							}
						}
					}
					if l.s.rep.rangeReads.Load()-before != 72 {
						t.Fatal("not native ranges")
					}
					m, used := ma918Cache(cache)
					var charged, owned, index int64
					for _, v := range m {
						charged += v.base
						owned += v.owned
						index += v.index
						if arm&1 != 0 {
							expected := v.owned
							if arm&2 != 0 {
								expected += v.index
							}
							if v.base != expected {
								t.Fatalf("entry accounting wrong: got %d expected %d", v.base, expected)
							}
						}
					}
					if used > limit || len(m) == 0 || (!mix && index != 0) {
						t.Fatal("unexpected cache accounting")
					}
					p95 := func(s []int64) int64 {
						if len(s) == 0 {
							return 0
						}
						sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
						return s[(len(s)*95-1)/100]
					}
					t.Logf("MA918 limit=%d mixed=%v round=%d arm=%d entries=%d reported=%d charged=%d owned=%d index=%d bodyp95=%d tailp95=%d", limit, mix, round, arm, len(m), used, charged, owned, index, p95(bodyTime), p95(tailTime))
				}
			}
		}
	}
	ma918Mode.Store(0)
}

var ma918Mode atomic.Int64

func TestMA918ChargeOnceAndOnlyForOwner(t *testing.T) {
	ma918Mode.Store(2)
	defer ma918Mode.Store(0)
	blocks := repTestBlocks(223, 93, 9182)
	archive := repTestCARv2(repTestCAR(blocks), blocks)
	open := func() *carRep {
		p, e := buildCAR(bytes.NewReader(archive), int64(len(archive)))
		mustOK(t, e)
		if p.indexMode != carIndexDerived {
			t.Fatal("fixture not derived")
		}
		return p
	}
	cache := newRepReadCache(1 << 20)
	id := [32]byte{9}
	p := open()
	const entrySize int64 = 5555
	cache.putDerived(id, p, entrySize)
	call := &repCall{ID: id, env: &repEnv{Cache: cache}}
	var wg sync.WaitGroup
	off := binary.LittleEndian.Uint64(archive[carV2PragmaLen+32:])
	for range 20 {
		wg.Go(func() {
			if !bytes.Equal(p.indexBytesOrRebuilt(call), archive[off:]) {
				t.Error("simultaneous build changed index bytes")
			}
		})
	}
	wg.Wait()
	if got := cache.derived[id].cost; got != entrySize+int64(cap(p.idxMemo)) {
		t.Fatalf("first index charged %d", got)
	}
	// Normal budget eviction retires a recipe; a linked read can still hold it.
	fresh := newRepReadCache(1 << 20)
	pOld := open()
	fresh.putDerived(id, pOld, entrySize)
	for z := byte(21); z < 26; z++ {
		fresh.putDerived([32]byte{z}, new(int), 250000)
	}
	if fresh.getDerived(id) != nil {
		t.Fatal("old entry wasn't evicted")
	}
	pNew := open()
	fresh.putDerived(id, pNew, entrySize)
	check := &repCall{ID: id, env: &repEnv{Cache: fresh}}
	if !bytes.Equal(pOld.indexBytesOrRebuilt(check), archive[off:]) {
		t.Fatal("evicted in-flight index changed")
	}
	if got := fresh.derived[id].cost; got != entrySize {
		t.Fatalf("replaced cache owner charged %d", got)
	}
	if !bytes.Equal(pNew.indexBytesOrRebuilt(check), archive[off:]) {
		t.Fatal("new owner index changed")
	}
	if got := fresh.derived[id].cost; got != entrySize+int64(cap(pNew.idxMemo)) {
		t.Fatalf("replacement failed to charge own index %d", got)
	}
}
