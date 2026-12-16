package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

var ma4262Mode atomic.Int32

func TestMA4262BlockedRange(t *testing.T) {
	g1CDCSpecific(t, "blocked range admission budget")
	dir, one := b5Blocked(t)
	l := b5Family(t)
	l.close()
	b5Repack(t, l.dir, repackOptions{BlockLog: 15})
	defer ma4262Mode.Store(0)
	for _, fixture := range []struct {
		name, dir, key string
		data           []byte
		off            int
	}{
		{"cdc", dir, "a", one, 700000},
		{"authority", l.dir, "k/v0", l.want["k/v0"], 900000},
	} {
		for _, mib := range []int{1, 32} {
			for _, policy := range []int32{0, 1} {
				t.Run(fmt.Sprintf("%s/%d/%d", fixture.name, mib, policy), func(t *testing.T) {
					t.Setenv("ZEROS3_CHUNK_CACHE_MIB", fmt.Sprint(mib))
					ma4262Mode.Store(policy)
					defer ma4262Mode.Store(0)
					s, e := OpenStore(fixture.dir)
					mustOK(t, e)
					defer s.Close()
					if s.ccache.stats().Budget != int64(mib)<<20 {
						t.Fatal("wrong budget")
					}
					s.purgeReadCaches()
					var record, stored, partial, blocked, maxLogical atomic.Int64
					s.packTrace = &packTrace{OnRecord: func(_ *[32]byte, _ int32, _ int64, sz, logical uint32, codec byte, _, _ int64) {
						record.Add(1)
						stored.Add(int64(sz))
						for m := maxLogical.Load(); int64(logical) > m; m = maxLogical.Load() {
							if maxLogical.CompareAndSwap(m, int64(logical)) {
								break
							}
						}
						if codec == packCodecBlocked {
							blocked.Add(1)
							if logical <= 64<<10 {
								partial.Add(1)
							}
						}
					}}
					srv, signer := newTestServerAndSignerFor(t, s)
					for pass := range 6 {
						st := s.ccache.stats()
						record.Store(0)
						stored.Store(0)
						partial.Store(0)
						blocked.Store(0)
						maxLogical.Store(0)
						o := fixture.off
						req := mustSignedRequest(t, signer, http.MethodGet, "http://test.invalid/b/"+fixture.key, nil)
						req.RequestURI = req.URL.RequestURI()
						req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", o, o+4095))
						out := httptest.NewRecorder()
						srv.ServeHTTP(out, req)
						if out.Code != 206 || !bytes.Equal(out.Body.Bytes(), fixture.data[o:o+4096]) {
							t.Fatal("signed blocked bytes changed", fixture.name, mib, policy, pass, out.Code)
						}
						now := s.ccache.stats()
						if now.Bytes > now.Budget || s.auth.active.Load() != 0 {
							t.Fatal("invalid read/cache completion")
						}
						if pass == 0 && partial.Load() == 0 {
							t.Fatal("blocked span control was not exercised", fixture.name)
						}
						if mib == 32 && pass >= 2 && record.Load() != 0 {
							t.Fatal("admissible repeat lost verified cache coverage", fixture.name, pass)
						}
						t.Logf("MA4262 span fixture=%s mib=%d policy=%d pass=%d stored=%d rec=%d blocked=%d partial=%d max_logical=%d shared_hits=%d admits=%d retained=%d",
							fixture.name, mib, policy, pass, stored.Load(), record.Load(), blocked.Load(), partial.Load(), maxLogical.Load(), now.Hits-st.Hits, now.Admits-st.Admits, now.Bytes)
					}
				})
			}
		}
	}
}
