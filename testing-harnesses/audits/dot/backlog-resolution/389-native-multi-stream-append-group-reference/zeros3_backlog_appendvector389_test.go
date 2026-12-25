package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type av389Part struct {
	key  string
	off  int64
	data []byte
}
type av389Result struct {
	entry *objectEntry
	err   error
}
type av389Ready struct {
	i        int
	intent   publicationIntent
	response chan av389Result
}

// Reference only: non-atomic per-member results; distinct keys and ordinary
// in-process buffered append. Uses the existing root group lifecycle; no change
// to durable transaction or journal format. No public wire or retry semantics.
func av389Group(s *Store, parts []av389Part) []av389Result {
	result := make([]av389Result, len(parts))
	ready := make(chan *av389Ready, len(parts))
	var wg sync.WaitGroup
	for i, p := range parts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			done := s.beginOp()
			defer done()
			sent := false
			defer func() {
				if !sent {
					ready <- nil
				}
			}()
			cur, sm, e := s.appendBase("b", p.key)
			if e != nil {
				result[i].err = e
				return
			}
			var size int64
			if cur != nil {
				size = cur.size
			}
			if size != p.off {
				result[i].err = errInvalidWriteOffset
				return
			}
			req := appendRequest{bucket: "b", key: p.key, off: p.off, size: int64(len(p.data)), contentType: "application/octet-stream"}
			m := &appendMember{req: req, data: p.data, sum: sha256.Sum256(p.data), haveSum: true}
			result[i].entry, result[i].err = s.av389Extend(cur, sm, []*appendMember{m}, nil, nil, nil, func(in publicationIntent) (*objectEntry, bool, error) {
				r := &av389Ready{i: i, intent: in, response: make(chan av389Result, 1)}
				sent = true
				ready <- r
				out := <-r.response
				return out.entry, false, out.err
			})
		}()
	}
	staged := make([]*av389Ready, len(parts))
	for range parts {
		if r := <-ready; r != nil {
			staged[r.i] = r
		}
	}
	var reqs []*rootCommitReq
	var members []*av389Ready
	var charge int
	flush := func() {
		s.submitRootCommits(reqs)
		for i, r := range reqs {
			members[i].response <- av389Result{r.entry, r.err}
		}
		reqs = nil
		members = nil
		charge = 0
	}
	for _, r := range staged {
		if r == nil {
			continue
		}
		in := r.intent
		// The worker retains its own operation epoch and ingest disposal until
		// the result is delivered. Use the exact ordinary deferred-record route.
		var id string
		var sum [32]byte
		var recs []segRecord
		var ok bool
		var e error
		if s.txnOn() {
			id, sum, recs, ok, e = s.prepareDeferred(in.man, in.ingested)
		}
		if e == nil && !ok {
			id, sum, e = s.publishManifestJoined(in.man, in.ingested)
		}
		if e != nil {
			r.response <- av389Result{err: e}
			continue
		}
		n := 0
		for _, rec := range recs {
			n += len(rec.data)
		}
		if len(reqs) > 0 && txnGroupMaxBytes > 0 && s.txnOn() && charge+n > txnGroupMaxBytes {
			flush()
		}
		reqs = append(reqs, &rootCommitReq{bucket: in.bucket, key: in.key, manUUID: id, manSHA: sum, man: in.man, check: in.check, seg: recs})
		members = append(members, r)
		charge += n
	}
	flush()
	wg.Wait()
	return result
}

func TestBacklogAppendVector389(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, streams := range []int{4, 16, 32} {
		for rep := 0; rep < 2; rep++ {
			for j := 0; j < 2; j++ {
				batch := (j+rep)%2 == 1
				dir, e := os.MkdirTemp(root, "appendvector389-")
				if e != nil {
					t.Fatal(e)
				}
				func() {
					defer os.RemoveAll(dir)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					var groups atomic.Int64
					old := testHook
					defer func() { testHook = old }()
					testHook = func(point string) {
						if point == hookAfterJournalWriteBeforeSync {
							groups.Add(1)
						}
					}
					const rounds = 24
					const piece = 1024
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					for i := range rounds {
						parts := make([]av389Part, streams)
						for w := range parts {
							start := w*rounds*piece + i*piece
							parts[w] = av389Part{fmt.Sprintf("stream/%03d", w), int64(i * piece), raw[start : start+piece]}
						}
						var res []av389Result
						if batch {
							res = av389Group(s, parts)
						} else {
							res = make([]av389Result, streams)
							var wg sync.WaitGroup
							goAt := make(chan struct{})
							for k, p := range parts {
								wg.Add(1)
								go func() {
									defer wg.Done()
									<-goAt
									done := s.beginOp()
									defer done()
									res[k].entry, res[k].err = s.appendObject(appendRequest{bucket: "b", key: p.key, off: p.off, size: piece, contentType: "application/octet-stream"}, bytes.NewReader(p.data))
								}()
							}
							close(goAt)
							wg.Wait()
						}
						for _, r := range res {
							if r.err != nil || r.entry == nil || r.entry.size != int64((i+1)*piece) {
								t.Fatal("append result", r.err)
							}
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					testHook = old
					t.Logf("streams=%d rep=%d explicit_group=%t appends=%d native_groups=%d wall=%v allocated=%d txn=%t", streams, rep, batch, streams*rounds, groups.Load(), wall, m1.TotalAlloc-m0.TotalAlloc, s.txnOn())
					if batch {
						// Deliberately stale ordinary append offset, alongside one valid
						// member: batching is not incorrectly advertised as all-or-nothing.
						out := av389Group(s, []av389Part{{"stream/000", 0, []byte("stale")}, {"extra", 0, []byte("valid")}})
						if out[0].err != errInvalidWriteOffset || out[1].err != nil {
							t.Fatal("per-member outcome", out[0].err, out[1].err)
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for w := range streams {
						key := fmt.Sprintf("stream/%03d", w)
						_, m, e := s.headServed("b", key)
						if e != nil {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, 0, rounds*piece)
						start := w * rounds * piece
						if e != nil || !bytes.Equal(got, raw[start:start+rounds*piece]) {
							t.Fatal("body", key, e)
						}
					}
					if batch {
						_, m, e := s.headServed("b", "extra")
						if e != nil {
							t.Fatal(e)
						}
						p, e := s.readServedRange(m, 0, 5)
						if e != nil || string(p) != "valid" {
							t.Fatal("valid member", e)
						}
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
				}()
			}
		}
	}
}
