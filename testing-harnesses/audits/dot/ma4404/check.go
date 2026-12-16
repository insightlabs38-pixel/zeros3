package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"
)

func TestMA4404BoundedWideAuthority(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	ok4394(t, e)
	defer s.Close()
	for _, b := range []string{"hot", "warm", "cold"} {
		ok4394(t, s.CreateBucket(b))
	}
	rs := (tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "cold", Tier: "cold"}, {Scope: "current", Bucket: "warm", Tier: "warm"}}}).resolver()
	creds := Credentials{AccessKeyID: "MA4400", SecretAccessKey: "local-only-fixture"}
	web := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer web.Close()
	cfg := syncClientConfig{Endpoint: web.URL, Creds: creds, Region: "us-east-1", HTTPClient: web.Client()}
	const size = 65536
	gen := rand.New(rand.NewPCG(4400, 7))
	oracle := map[string]chunkWant{}
	records := 0
	var tree func(int) ([]byte, [32]byte)
	tree = func(depth int) ([]byte, [32]byte) {
		b := make([]byte, size)
		var raw []byte
		var refs []xdBaseRef
		if depth == 0 {
			for i := range b {
				b[i] = byte(gen.Uint32())
			}
			raw = b
		} else {
			var starts []xdSrc
			var ops []xdOp
			fan := 3
			if depth == 3 {
				fan = 4
			}
			offTarget := 0
			for j := range fan {
				c, sha := tree(depth - 1)
				starts = append(starts, xdSrc{sha, c})
				w := size / fan
				if j == fan-1 {
					w = size - offTarget
				}
				off := ((j + depth) % fan) * (size / fan)
				copy(b[offTarget:offTarget+w], c[off:off+w])
				ops = append(ops, xdOp{tpos: int64(offTarget), n: int64(w), base: j, off: int64(off)})
				offTarget += w
			}
			raw, refs, e = xdEncodeOps(starts, ops, b, 0)
			ok4394(t, e)
			if len(refs) != fan {
				t.Fatal("fixture lacks expected actual decoded deps", depth, len(refs))
			}
		}
		sha := sha256.Sum256(b)
		rec := &authRecord{SHA: sha, Size: size, Gen: 1, Form: authFormPin}
		if depth > 0 {
			rec.Form, rec.Depth, rec.Bases = authFormDelta, byte(depth), refs
		}
		rec.Pieces, e = s.authWritePieces(t.Context(), raw)
		ok4394(t, e)
		ok4394(t, s.authPublish(rec))
		for _, p := range rec.Pieces {
			oracle[fmt.Sprintf("%x", p.SHA)] = chunkWant{t: tierHot, mask: 7}
		}
		records++
		return b, sha
	}
	top, _ := tree(3)
	if records != 53 {
		t.Fatal("closure fixture shape changed", records)
	}
	for j := range 384 {
		bucket := []string{"cold", "warm", "hot"}[j%3]
		w, b, e := cfg.signAndDo(t.Context(), http.MethodPut, fmt.Sprintf("/%s/o-%03d", bucket, j), top, nil)
		ok4394(t, e)
		if w.StatusCode != 200 {
			t.Fatal("signed alias upload", w.StatusCode, string(b))
		}
	}
	for round := range 6 {
		for j := range 2 {
			stock := (j+round)%2 == 0
			ma4394Stock.Store(stock)
			var x, y runtime.MemStats
			runtime.ReadMemStats(&x)
			start := cpu4394(t)
			for range 4 {
				tg := &tierTargets{want: map[string]chunkWant{}}
				rr, e := s.computeReachabilityObserved(false, tg.observer(rs))
				ok4394(t, e)
				if !rr.OK() || rr.AuthManifests != 384 || !reflect.DeepEqual(oracle, tg.want) {
					t.Fatal("wide projection differs", rr.OK(), rr.AuthManifests, len(tg.want), len(oracle))
				}
			}
			spent := cpu4394(t) - start
			runtime.ReadMemStats(&y)
			t.Logf("MA4404 stock=%t round=%d alloc=%d cpu_ns=%d", stock, round, y.TotalAlloc-x.TotalAlloc, spent)
		}
	}
	served := s.auth.reads.Load()
	n := int64(0)
	for j := 0; j < 384; j += 19 {
		n++
		bucket := []string{"cold", "warm", "hot"}[j%3]
		r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, fmt.Sprintf("/%s/o-%03d", bucket, j), nil, nil)
		ok4394(t, e)
		if r.StatusCode != 200 || !bytes.Equal(b, top) {
			t.Fatal("wide signed reconstruction changed", j, r.StatusCode)
		}
	}
	if s.auth.reads.Load()-served != n {
		t.Fatalf("signed GET bypassed authoritative resolver: %d/%d", s.auth.reads.Load()-served, n)
	}
	t.Logf("MA4404 %d exact signed authoritative responses (no CDC fallbacks)", n)
}
