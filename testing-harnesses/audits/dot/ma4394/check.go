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
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
)

var ma4394Stock atomic.Bool

func ok4394(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func cpu4394(t *testing.T) int64 {
	var r syscall.Rusage
	ok4394(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA4394RealTierRefold(t *testing.T) {
	for _, depth := range []int{0, 1, authHardDepth} {
		t.Run(fmt.Sprintf("depth%d", depth), func(t *testing.T) {
			dir := t.TempDir()
			s, e := openStoreWith(dir, true, true, true)
			ok4394(t, e)
			defer func() { ok4394(t, s.Close()) }()
			pol := tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "cold", Tier: "cold"}, {Scope: "current", Bucket: "warm", Tier: "warm"}}}
			type entry struct {
				b, k string
				data []byte
			}
			var entries []entry
			for _, b := range []string{"cold", "warm", "hot"} {
				ok4394(t, s.CreateBucket(b))
			}
			ok4394(t, saveTierPolicy(dir, pol))
			rs := pol.resolver()
			creds := Credentials{AccessKeyID: "MA4394", SecretAccessKey: "local-only-signed-fixture"}
			upload := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer upload.Close()
			up := syncClientConfig{Endpoint: upload.URL, Creds: creds, Region: "us-east-1", HTTPClient: upload.Client()}

			ownerMask := map[[32]byte]uint8{}
			for family := range 8 {
				v := make([]byte, 64<<10)
				r := rand.New(rand.NewPCG(4394, uint64(family+1)))
				for i := range v {
					v[i] = byte(r.Uint32())
				}
				var tree [][]byte
				for d := 0; d <= depth; d++ {
					x := slices.Clone(v)
					x[435+d*499] ^= byte(1 + d)
					rec := &authRecord{SHA: sha256.Sum256(x), Size: int64(len(x)), Gen: 1, Form: authFormPin}
					raw := x
					if d > 0 {
						var refs []xdBaseRef
						raw, refs, e = xdEncode([]xdSrc{{sha256.Sum256(v), v}}, x, 0)
						ok4394(t, e)
						rec.Form, rec.Depth, rec.Bases = authFormDelta, byte(d), refs
					}
					rec.Pieces, e = s.authWritePieces(t.Context(), raw)
					ok4394(t, e)
					ok4394(t, s.authPublish(rec))
					tree = append(tree, x)
					v = x
				}
				for i := range 36 {
					b := []string{"cold", "warm", "hot"}[(i+family)%3]
					k := fmt.Sprintf("f%02d-k%02d", family, i)
					use := depth
					if i%5 == 0 {
						use = i % len(tree)
					}
					body := tree[use]
					r, data, e := up.signAndDo(t.Context(), http.MethodPut, "/"+b+"/"+k, body, map[string]string{"Content-Type": "application/octet-stream"})
					ok4394(t, e)
					if r.StatusCode != 200 {
						t.Fatal(r.StatusCode, string(data))
					}
					entries = append(entries, entry{b, k, body})
					req := uint8(1) << rs.resolve(scopeCurrent, b, k)
					for j := 0; j <= use; j++ {
						ownerMask[sha256.Sum256(tree[j])] |= req
					}
				}
			}
			check := func() {
				want := map[string]chunkWant{}
				for sha, mask := range ownerMask {
					r, e := s.authLoad(sha)
					ok4394(t, e)
					if r == nil {
						t.Fatal("missing fixture record", sha)
					}
					own, e := s.authOwnChunks(r)
					ok4394(t, e)
					for _, x := range own {
						w := want[x.SHA256]
						w.mask |= mask
						for tr := tierHot; tr <= tierCold; tr++ {
							if w.mask&(1<<tr) != 0 {
								w.t = tr
								break
							}
						}
						want[x.SHA256] = w
					}
				}
				for round := range 4 {
					for j := range 2 {
						stock := (j+round)%2 == 0
						ma4394Stock.Store(stock)
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						start := cpu4394(t)
						for range 3 {
							tg := &tierTargets{want: map[string]chunkWant{}}
							rr, e := s.computeReachabilityObserved(false, tg.observer(rs))
							ok4394(t, e)
							if !rr.OK() || rr.AuthManifests != len(entries) {
								t.Fatalf("unexpected graph: %t %d/%d", rr.OK(), rr.AuthManifests, len(entries))
							}
							if !reflect.DeepEqual(want, tg.want) {
								t.Fatalf("tier oracle changed stock=%t got=%d want=%d", stock, len(tg.want), len(want))
							}
						}
						spent := cpu4394(t) - start
						runtime.ReadMemStats(&z)
						t.Logf("MA4394 depth=%d round=%d stock=%t alloc=%d cpu_ns=%d", depth, round, stock, z.TotalAlloc-a.TotalAlloc, spent)
					}
				}
			}
			check()
			upload.Close()
			ok4394(t, s.Close())
			s, e = openStoreWith(dir, true, true, true)
			ok4394(t, e)
			check()

			srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer srv.Close()
			cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1", HTTPClient: srv.Client()}
			for i := 0; i < len(entries); i += 23 {
				x := entries[i]
				r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, "/"+x.b+"/"+x.k, nil, nil)
				ok4394(t, e)
				if r.StatusCode != 200 || !bytes.Equal(b, x.data) {
					t.Fatal("signed reconstruction differs", i, r.StatusCode)
				}
			}
		})
	}
}
