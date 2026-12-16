package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func ma4250Budgets(t *testing.T, l *authLab, key, family, mode string, m manifestV1, old, cur []byte) {
	t.Helper()
	const width = 512 << 10
	if len(old) <= width || len(cur) <= width {
		t.Fatal("cache fixture too small")
	}
	header := int(binary.LittleEndian.Uint64(old[:8])) + 8
	if header <= 0 || header >= len(old) {
		t.Fatal("invalid pinned numeric header")
	}
	budgets, rounds := []int{0, 1, 2, 4, 8, 16, 32}, 4
	if testRace {
		budgets, rounds = []int{0, 2, 8, 32}, 3
	}
	for _, mib := range budgets {
		for _, compete := range []bool{false, true} {
			l.close()
			t.Setenv("ZEROS3_CHUNK_CACHE_MIB", fmt.Sprint(mib))
			l.open()
			l.s.SetAuthorityCache(0)
			l.s.SetWindowCache(0)
			if c := l.s.ccache.stats(); c.Budget != int64(mib)<<20 || c.Entries != 0 || c.Bytes != 0 {
				t.Fatal("cache did not start empty", mib, c)
			}
			srv, signer := newTestServerAndSignerFor(t, l.s)
			competitor := func(j int) {
				o := (j * 663551) % (len(cur) - width + 1)
				req := mustSignedRequest(t, signer, http.MethodGet, "http://test.invalid/b/"+key, nil)
				req.RequestURI = req.URL.RequestURI()
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", o, o+width-1))
				out := httptest.NewRecorder()
				srv.ServeHTTP(out, req)
				if out.Code != 206 || !bytes.Equal(out.Body.Bytes(), cur[o:o+width]) {
					t.Fatal("signed control changed", mib, compete, out.Code, o)
				}
			}
			for round := range rounds {
				if compete && round > 0 {
					for j := range 8 {
						competitor(j)
					}
				}
				a := &ma4172Reads{}
				before := l.s.ccache.stats()
				func() {
					if !ma4172IO.CompareAndSwap(nil, a) {
						t.Fatal("meter busy")
					}
					defer ma4172IO.Store(nil)
					for j := range 8 {
						o := (j*109881 + header - 3) % (len(old) - width + 1)
						if j == 1 {
							o = len(old) - width
						}
						got, e := df110Read(l.s, m, int64(o), int64(o+width-1))
						mustOK(t, e)
						if !bytes.Equal(got, old[o:o+width]) {
							t.Fatal("archive bytes changed", mib, compete, round, j)
						}
					}
				}()
				after := l.s.ccache.stats()
				if after.Bytes > after.Budget || mib == 0 && (after.Admits > 0 || after.Hits > 0) {
					t.Fatal("invalid verified cache state", mib, after)
				}
				t.Logf("MA4250 sweep family=%s mode=%s mib=%d competition=%t round=%d packed=%d calls=%d loose=%d loose_calls=%d hits=%d admits=%d evictions=%d retained=%d entries=%d",
					family, mode, mib, compete, round, a.packBytes.Load(), a.packCalls.Load(), a.looseBytes.Load(), a.looseCalls.Load(),
					after.Hits-before.Hits, after.Admits-before.Admits, after.Evictions-before.Evictions, after.Bytes, after.Entries)
			}
			competitor(0)
		}
	}
	// Re-establish the outer cold control before the next subtest.
	l.close()
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	l.open()
}
