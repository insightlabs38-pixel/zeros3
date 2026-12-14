package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"time"
)

func ma3305Roster(st *packState) (map[[2]string]bool, uint64, int) {
	seen := map[[2]string]bool{}
	h, n := uint64(0), 0
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		seen[[2]string{p.tier.String(), p.id}] = true
		h += sealedPackKey(p.tier, p.id)
		n++
	}
	return seen, h, n
}

func TestMA3305PublicationAtRosterCut(t *testing.T) {
	oldSeg, oldMin := smallObjectSegments, directPackMinBytes
	smallObjectSegments, directPackMinBytes = false, 64<<10
	defer func() { smallObjectSegments, directPackMinBytes = oldSeg, oldMin }()
	defer ma3305Early.Store(false)
	defer ma3305Cut.Store(nil)
	for _, fast := range []bool{false, true} {
		t.Run(fmt.Sprint(fast), func(t *testing.T) {
			ma3305Early.Store(fast)
			root, _ := df22Store(t, 4, 1_200_000)
			s, e := OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			old := s.packSnap()
			roster, want, count := ma3305Roster(old)
			if count == 0 {
				t.Fatal("missing original physical packs")
			}
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			resume := func() { once.Do(func() { close(release) }) }
			defer resume()
			hook := func(q *Store) {
				if q == s {
					close(entered)
					<-release
				}
			}
			ma3305Cut.Store(&hook)
			defer ma3305Cut.Store(nil)
			type marked struct {
				ep  *maintEpoch
				err error
			}
			epoch := make(chan marked, 1)
			go func() { ep, e := s.maintBegin(); epoch <- marked{ep, e} }()
			select {
			case <-entered:
			case <-time.After(4 * time.Second):
				t.Fatal("mark never reached roster cut")
			}
			api, sign := newTestServerAndSignerFor(t, s)
			arrival := make(chan struct{}, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPut {
					arrival <- struct{}{}
				}
				api.ServeHTTP(w, r)
			}))
			defer func() { resume(); server.Close() }()
			reqPayload := make([]byte, 1_300_000)
			rng := rand.New(rand.NewPCG(333, 511))
			for i := range reqPayload {
				reqPayload[i] = byte(rng.Uint64())
			}
			req := mustSignedRequest(t, sign, "PUT", server.URL+"/b/newer", reqPayload)
			result := make(chan error, 1)
			go func() {
				res, e := server.Client().Do(req)
				if e != nil {
					result <- e
					return
				}
				io.Copy(io.Discard, res.Body)
				res.Body.Close()
				if res.StatusCode != http.StatusOK {
					e = fmt.Errorf("put status %d", res.StatusCode)
				}
				result <- e
			}()
			select {
			case <-arrival:
			case <-time.After(4 * time.Second):
				t.Fatal("signed PUT did not reach server")
			}
			if fast {
				select {
				case e := <-result:
					mustOK(t, e)
				case <-time.After(8 * time.Second):
					t.Fatal("signed PUT stuck behind roster")
				}
				if s.maint.Load() == nil {
					t.Fatal("writer ran before the epoch could pin")
				}
			} else {
				select {
				case e := <-result:
					t.Fatal("stock PUT escaped the locked roster", e)
				case <-time.After(50 * time.Millisecond):
				}
			}
			resume()
			var x marked
			select {
			case x = <-epoch:
			case <-time.After(5 * time.Second):
				t.Fatal("epoch did not finish after releasing roster")
			}
			mustOK(t, x.err)
			defer s.maintEnd(x.ep)
			if !fast {
				mustOK(t, <-result)
			}
			if !reflect.DeepEqual(roster, x.ep.packs0) || x.ep.idle.packs != want || x.ep.idle.npacks != count {
				t.Fatal("captured roster changed", len(roster), len(x.ep.packs0))
			}
			now, _, _ := ma3305Roster(s.packSnap())
			incoming := 0
			for k := range now {
				if !roster[k] {
					incoming++
				}
			}
			if incoming == 0 {
				t.Fatal("signed PUT did not publish a real new pack")
			}
			end, _ := s.journalEnd()
			m, _, e := s.journalRoots(x.ep.jOff, end, x.ep.jSeq)
			mustOK(t, e)
			if len(m) != 1 || m[0].Key != "newer" {
				t.Fatal("new root not reconciled", m)
			}
			digest := uuidPinKey(m[0].ManifestUUID)
			shard := x.ep.pins.shard(&digest)
			shard.mu.Lock()
			pin := shard.m[digest]
			shard.mu.Unlock()
			if pin.flags&pinPinned == 0 {
				t.Fatal("new manifest not pinned")
			}
			res, e := server.Client().Do(mustSignedRequest(t, sign, "GET", server.URL+"/b/newer", nil))
			mustOK(t, e)
			check, e := io.ReadAll(res.Body)
			res.Body.Close()
			mustOK(t, e)
			if res.StatusCode != http.StatusOK || !bytes.Equal(check, reqPayload) {
				t.Fatal("wrong signed readback", res.StatusCode, len(check))
			}
			t.Logf("MA3305 exact fast=%t completed_at_cut=%t original=%d separate_new=%d pinned=true", fast, fast, count, incoming)
		})
	}
}

func TestMA3305DenseRosterSame(t *testing.T) {
	defer ma3305Hold.Store(nil)
	for _, n := range []int{8, 8192, 32768} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		orig := s.packSnap()
		st := &packState{packs: make([]packInfo, n), gone: make([]uint64, (n+63)/64)}
		for i := range n {
			st.packs[i] = packInfo{id: fmt.Sprintf("%064x", i), tier: tier(i % 3), open: i%11 == 0}
			if i%31 == 0 {
				st.gone[i/64] |= 1 << uint(i%64)
			}
		}
		s.packSt.Store(st)
		roster, want, count := ma3305Roster(st)
		var hold time.Duration
		fn := func(x *Store, d time.Duration) {
			if x == s {
				hold = d
			}
		}
		ma3305Hold.Store(&fn)
		for _, fast := range []bool{false, true, false} {
			hold = 0
			ma3305Early.Store(fast)
			start := time.Now()
			ep, e := s.maintBegin()
			mustOK(t, e)
			dur := time.Since(start)
			if !reflect.DeepEqual(roster, ep.packs0) || ep.idle.packs != want || ep.idle.npacks != count {
				t.Fatal("dense roster changed", n)
			}
			s.maintEnd(ep)
			t.Logf("MA3305 sample n=%d fast=%t total_ns=%d lock_ns=%d sealed=%d", n, fast, dur.Nanoseconds(), hold.Nanoseconds(), count)
		}
		s.packSt.Store(orig)
		mustOK(t, s.Close())
	}
	ma3305Early.Store(false)
}
