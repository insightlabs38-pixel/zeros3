package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeAuthorityAbsence2623(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	for _, group := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%v", group), func(t *testing.T) {
			oldWanted, oldExplicit := agWanted, agExplicit
			agWanted, agExplicit = group, group
			defer func() { agWanted, agExplicit = oldWanted, oldExplicit }()
			s, e := openStoreWith(t.TempDir(), true, true, true)
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			var sums [][32]byte
			for offset := 0; offset < 512; offset += 64 {
				q := TransactionRequest{Version: 1}
				for i := offset; i < offset+64; i++ {
					b := raw[i*4096 : (i+1)*4096]
					q.Do = append(q.Do, TransactionChange{Put: fmt.Sprintf("s3://fixture/item-%04d", i), Base64: b})
					sums = append(sums, sha256.Sum256(b))
				}
				_, e = s.Transact(t.Context(), q)
				must(e)
			}
			pin := func(i int) {
				key := fmt.Sprintf("item-%04d", i)
				_, m, e := s.HeadObject("fixture", key)
				must(e)
				must(s.authEnsurePin(&authObj{sha: sums[i], man: m, bucket: "fixture", key: key}))
			}
			pin(0)
			if !s.maintOwner || !s.auth.mayHave.Load() {
				t.Fatal("not exclusive native owner")
			}

			for rep := 0; rep < 4; rep++ {
				for _, mode := range []string{"stock", "local-hint"} {
					start := time.Now()
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					count := 0
					for j := 0; j < 20; j++ {
						for _, sha := range sums[1:] {
							var r *authRecord
							var e error
							if mode == "stock" {
								r, e = s.authLoad(sha)
							} else {
								r, e = s.authServeRecord(sha, false)
							}
							must(e)
							if r != nil {
								t.Fatal("unexpected initial native record")
							}
							count++
						}
					}
					runtime.ReadMemStats(&post)
					t.Logf("grouped=%v rep=%d arm=%s exact misses=%d wall=%s allocations=%d", group, rep, mode, count, time.Since(start), post.TotalAlloc-pre.TotalAlloc)
				}
			}
			r, e := s.authServeRecord(sums[257], false)
			must(e)
			if r != nil {
				t.Fatal("prior absence")
			}
			before := s.auth.gen.Load()
			pin(257)
			after := s.auth.gen.Load()
			if after <= before {
				t.Fatal("native generation")
			}
			r, e = s.authServeRecord(sums[257], false)
			must(e)
			if r == nil || r.SHA != sums[257] {
				t.Fatal("local cache failed new record")
			}
			// A distinct shared open never uses this owner-local hint even if caller supplies same cache object.
			ro, e := OpenStoreShared(s.root)
			must(e)
			r, e = ro.authServeRecord(sums[257], false)
			must(e)
			if r == nil {
				t.Fatal("shared lookup hidden")
			}
			must(s.AuthorityRevert(sums[257]))
			r, e = ro.authServeRecord(sums[257], false)
			must(e)
			if r != nil {
				t.Fatal("shared stale presence")
			}
			must(ro.Close())
			r, e = s.authServeRecord(sums[257], false)
			must(e)
			if r != nil {
				t.Fatal("post revert")
			}
			g := s.auth.gen.Load()
			if g <= after {
				t.Fatal("retire generation")
			}
			_, body, e := s.GetObject("fixture", "item-0257")
			must(e)
			if sha256.Sum256(body) != sums[257] {
				t.Fatal("exact object after revert")
			}
			// Actual publication is visible before its deferred generation update.
			// The changing guard must disable the existing cached absence then.
			r, e = s.authServeRecord(sums[258], false)
			must(e)
			if r != nil {
				t.Fatal("in-flight initial absence")
			}
			_, m, e := s.HeadObject("fixture", "item-0258")
			must(e)
			ready, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			priorHook := testHook
			testHook = func(point string) {
				if point == hookAuthPublished {
					close(ready)
					<-release
				}
			}
			go func() { done <- s.authEnsurePin(&authObj{sha: sums[258], man: m, bucket: "fixture", key: "item-0258"}) }()
			var early error
			select {
			case <-ready:
				if s.auth.changing.Load() == 0 || s.auth.gen.Load() != g {
					early = fmt.Errorf("publication not in deferred generation interval")
				}
				r, e = s.authServeRecord(sums[258], false)
				if e != nil || r == nil {
					early = fmt.Errorf("in-flight publication hidden: %v", e)
				}
				close(release)
				e = <-done
			case e = <-done:
				close(release)
				early = fmt.Errorf("publication hook not reached")
			}
			testHook = priorHook
			must(e)
			must(early)
			must(s.AuthorityRevert(sums[258]))
			// Actual served full object/range reader must use the same foreground decision,
			// without changing bytes. Negative map must remain bounded under unique misses.
			for i := 0; i < 3; i++ {
				for _, j := range []int{1, 17, 257, 258, 511} {
					_, m, e := s.HeadObject("fixture", fmt.Sprintf("item-%04d", j))
					must(e)
					sm, e := newServedManifest(m, [32]byte{})
					must(e)
					r := s.openServedReaderFor(sm, byteRange{start: 111, end: 2222}, false)
					var got []byte
					for {
						p, e := r.next()
						if e == io.EOF {
							break
						}
						if e != nil {
							r.close()
							t.Fatal(e)
						}
						got = append(got, p...)
					}
					r.close()
					if !bytes.Equal(got, raw[j*4096+111:j*4096+2223]) {
						t.Fatal("served range")
					}
				}
			}
			bgSHA := sha256.Sum256([]byte("unique background control"))
			_, e = s.authServeRecord(bgSHA, true)
			must(e)
			s.auth.negativeMu.RLock()
			_, cachedBG := s.auth.negative[bgSHA]
			s.auth.negativeMu.RUnlock()
			if cachedBG {
				t.Fatal("background acquired serving hint")
			}
			for i := 0; i < 3072; i++ {
				sha := sha256.Sum256([]byte(fmt.Sprintf("unique benign missing content %d", i)))
				r, e := s.authServeRecord(sha, false)
				must(e)
				if r != nil {
					t.Fatal("unexpected record")
				}
			}
			s.auth.negativeMu.RLock()
			cached, order := len(s.auth.negative), len(s.auth.negativeOrder)
			s.auth.negativeMu.RUnlock()
			if cached != authNegativeMax || order != authNegativeMax {
				t.Fatal("bounded cache", cached, order)
			}
			t.Logf("actual served range exact, background bypass, bounds=%d/%d", cached, order)
			verdict, e := s.Verify(true)
			must(e)
			if !verdict.OK() {
				t.Fatal(verdict.Issues)
			}
			t.Logf("actual local owner publication/revert exact generation=%d/%d/%d shared bypass and deep exact", before, after, g)
		})
	}
}
