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

func TestMA4400WideAuthority(t *testing.T) {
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
			for j := range 4 {
				c, sha := tree(depth - 1)
				starts = append(starts, xdSrc{sha, c})
				const w = size / 4
				off := (j + depth) % 4 * w
				copy(b[j*w:(j+1)*w], c[off:off+w])
				ops = append(ops, xdOp{tpos: int64(j * w), n: w, base: j, off: int64(off)})
			}
			raw, refs, e = xdEncodeOps(starts, ops, b, 0)
			ok4394(t, e)
			if len(refs) != 4 {
				t.Fatal("fixture lacks four actual decoded deps", depth, len(refs))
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
	if records != 85 {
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
			t.Logf("MA4400 stock=%t round=%d alloc=%d cpu_ns=%d", stock, round, y.TotalAlloc-x.TotalAlloc, spent)
		}
	}
	for j := 0; j < 384; j += 19 {
		bucket := []string{"cold", "warm", "hot"}[j%3]
		r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, fmt.Sprintf("/%s/o-%03d", bucket, j), nil, nil)
		ok4394(t, e)
		if r.StatusCode != 200 || !bytes.Equal(b, top) {
			t.Fatal("wide signed reconstruction changed", j, r.StatusCode)
		}
	}
}
