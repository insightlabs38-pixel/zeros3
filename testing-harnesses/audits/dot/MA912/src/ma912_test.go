package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"unsafe"
)

type ma912Row struct{ base, owned, index int64 }

func ma912Cache(c *repReadCache) (map[[32]byte]ma912Row, int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[[32]byte]ma912Row{}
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
		out[id] = ma912Row{base: v.cost, owned: x, index: int64(cap(p.idxMemo))}
	}
	return out, c.cost
}
func TestMA912CARCacheMemory(t *testing.T) {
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
	cr := Credentials{AccessKeyID: "MA912_LOCAL", SecretAccessKey: "local-fixture-only"}
	sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
	done := make(chan struct{}, 1)
	api := NewServer(l.s, cr, "us-east-1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { api.ServeHTTP(w, r); done <- struct{}{} }))
	defer srv.Close()
	for _, limit := range []int64{2 << 20, 4 << 20, repReadCacheBytes} {
		var body map[[32]byte]ma912Row
		for _, tail := range []bool{false, true} {
			cache := newRepReadCache(limit)
			l.s.rep.rc.Store(cache)
			for k := 0; k < 3; k++ {
				old := l.s.rep.rangeReads.Load()
				for _, a := range all {
					lo := 133
					if tail {
						lo = a.ix + 7
					}
					const n = 1024
					res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/"+a.key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+n-1)})
					b, e := io.ReadAll(res.Body)
					res.Body.Close()
					<-done
					mustOK(t, e)
					if res.StatusCode != 206 || !bytes.Equal(b, a.data[lo:lo+n]) {
						t.Fatal("signed representation range differs")
					}
				}
				if l.s.rep.rangeReads.Load()-old != int64(len(all)) {
					t.Fatal("expected native ranges")
				}
				m, used := ma912Cache(cache)
				var charged, allocated, index int64
				for _, v := range m {
					charged += v.base
					allocated += v.owned
					index += v.index
				}
				if ((tail && index == 0) || (!tail && index != 0)) || used > limit || len(m) == 0 {
					t.Fatalf("unexpected index/limit ledger %v %d %d %d", tail, index, used, len(m))
				}
				t.Logf("limit=%d tail=%v pass=%d entries=%d reportedTotal=%d carCharged=%d carBaseOwned=%d carIndexOwned=%d", limit, tail, k, len(m), used, charged, allocated, index)
				if k == 2 && !tail {
					body = m
				}
				if k == 2 && tail {
					var both int
					var delta int64
					for id, x := range m {
						if q, match := body[id]; match {
							both++
							if q.base != x.base || q.owned != x.owned {
								t.Fatal("base entry estimates differ")
							}
							delta += x.index
						}
					}
					if both == 0 || delta == 0 {
						t.Fatal("no matched memo growth")
					}
					t.Logf("limit=%d sameIDs=%d matchedUnchargedIndexCapacity=%d", limit, both, delta)
				}
			}
		}
	}
}
