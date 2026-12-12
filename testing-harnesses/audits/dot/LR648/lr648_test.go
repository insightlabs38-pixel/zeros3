package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lr630Member struct {
	path, out string
	side      remoteSidecar
}

func (m *lr630Member) span() lr629Span {
	return lr629Span{m.side.Offset + packHeaderSize, m.side.Offset + m.side.IndexOffset}
}
func lr630Windows(m []lr630Member, max, gap int64) []lr629Span {
	var w []lr629Span
	for _, p := range m {
		s := p.span()
		for s.lo < s.hi {
			if len(w) > 0 {
				x := &w[len(w)-1]
				if s.lo >= x.hi && s.lo-x.hi <= gap && s.lo-x.lo < max {
					x.hi = min(s.hi, x.lo+max)
					s.lo = x.hi
					continue
				}
			}
			k := min(s.hi, s.lo+max)
			w = append(w, lr629Span{s.lo, k})
			s.lo = k
		}
	}
	return w
}
func lr630Prepare(m lr630Member) error {
	src, e := os.Open(m.path)
	if e != nil {
		return e
	}
	defer src.Close()
	var stub [packHeaderSize]byte
	if _, e = src.ReadAt(stub[:], 0); e != nil {
		return e
	}
	h, e := stubPackHeader(stub[:])
	if e != nil {
		return e
	}
	dst, e := os.OpenFile(m.out, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	if _, e = dst.Write(h[:]); e == nil {
		_, e = dst.Seek(m.side.IndexOffset, io.SeekStart)
		if e == nil {
			var n int64
			n, e = io.Copy(dst, io.NewSectionReader(src, m.side.IndexOffset, m.side.Size-m.side.IndexOffset))
			if e == nil && n != m.side.Size-m.side.IndexOffset {
				e = io.ErrUnexpectedEOF
			}
		}
	}
	if cerr := dst.Close(); e == nil {
		e = cerr
	}
	return e
}

type lr648Job struct {
	key string
	m   []lr630Member
	w   lr629Span
}

func lr648Candidate(t *testing.T, rs *remoteStore, groups map[string][]lr630Member, dir string) int32 {
	t.Helper()
	var jobs []lr648Job
	keys := slices.Sorted(maps.Keys(groups))
	for _, k := range keys {
		m := groups[k]
		for _, p := range m {
			if e := lr630Prepare(p); e != nil {
				t.Fatal(e)
			}
		}
		for _, w := range lr630Windows(m, remoteScanWindow, 4<<10) {
			jobs = append(jobs, lr648Job{k, m, w})
		}
	}
	q := make(chan lr648Job, len(jobs))
	errs := make(chan error, len(jobs))
	var active, peak atomic.Int32
	var wg sync.WaitGroup
	for _, j := range jobs {
		q <- j
	}
	close(q)
	for range min(remoteRecallPacks, len(jobs)) {
		wg.Go(func() {
			scratch := make([]byte, remoteScanWindow)
			for j := range q {
				n := active.Add(1)
				for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
				}
				e := lr648Window(rs, j, scratch)
				active.Add(-1)
				if e != nil {
					errs <- e
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	for _, k := range keys {
		for _, p := range groups[k] {
			f, e := os.OpenFile(p.out, os.O_RDWR, 0)
			if e != nil {
				t.Fatal(e)
			}
			e = f.Sync()
			if ce := f.Close(); e == nil {
				e = ce
			}
			if e != nil {
				t.Fatal(e)
			}
			pi, _, e := verifyPackFile(p.out)
			if e != nil || pi.id != p.side.ID {
				t.Fatalf("pack verify %v id=%s want=%s", e, pi.id, p.side.ID)
			}
			if e = syncDir(dir); e != nil {
				t.Fatal(e)
			}
		}
	}
	return peak.Load()
}
func lr648Window(rs *remoteStore, j lr648Job, scratch []byte) error {
	w := j.w
	buf := scratch[:w.hi-w.lo]
	if e := rs.readAt(j.key, j.m[0].side.ObjectSize, buf, w.lo, false); e != nil {
		return e
	}
	for _, p := range j.m {
		span := p.span()
		lo, hi := max(w.lo, span.lo), min(w.hi, span.hi)
		if lo >= hi {
			continue
		}
		f, e := os.OpenFile(p.out, os.O_WRONLY, 0)
		if e != nil {
			return e
		}
		n, e := f.WriteAt(buf[lo-w.lo:hi-w.lo], lo-p.side.Offset)
		if ce := f.Close(); e == nil {
			e = ce
		}
		if e != nil {
			return e
		}
		if int64(n) != hi-lo {
			return io.ErrShortWrite
		}
	}
	return nil
}
func TestLR648FourWorkerWindowGrouping(t *testing.T) {
	r := newDF22Remote(t)
	for _, lane := range []struct {
		name    string
		n, sat  int
		bundled bool
	}{
		{"single", 8, 1, false}, {"all", 32, 1, true}, {"survivor-quarter", 32, 4, true},
	} {
		for _, rtt := range []time.Duration{0, 15 * time.Millisecond, 80 * time.Millisecond} {
			for rep := range 3 {
				name := fmt.Sprintf("%s-%d-r%d", lane.name, rtt/time.Millisecond, rep)
				t.Run(name, func(t *testing.T) {
					below := int64(0)
					if lane.bundled {
						below = 4 << 20
					}
					dir, want := df38Setup(t, r, name, lane.n, below)
					proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
						if q.Method == http.MethodGet && q.Header.Get("Range") != "" {
							time.Sleep(rtt)
						}
						df38Forward(w, q, r.url)
					}))
					defer proxy.Close()
					df38Repoint(t, dir, proxy.URL)
					closeRemoteStore(dir)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					rs, e := remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					out := t.TempDir()
					groups := map[string][]lr630Member{}
					for _, p := range s.packSnap().packs {
						b := remoteBodyAt(p.path)
						if b == nil || b.side.IndexOffset <= packHeaderSize {
							continue
						}
						groups[b.side.Key] = append(groups[b.side.Key], lr630Member{p.path, filepath.Join(out, p.id+packFileSuffix), b.side})
					}
					ext := map[string][]lr629Span{}
					var ids []string
					for k, m := range groups {
						slices.SortFunc(m, func(a, b lr630Member) int {
							if a.side.Offset < b.side.Offset {
								return -1
							}
							if a.side.Offset > b.side.Offset {
								return 1
							}
							return strings.Compare(a.side.ID, b.side.ID)
						})
						var keep []lr630Member
						for i, p := range m {
							if i%lane.sat == 0 {
								keep = append(keep, p)
								ids = append(ids, p.side.ID)
								ext[k] = append(ext[k], p.span())
							}
						}
						groups[k] = keep
					}
					ref := lr629Cost(ext, remoteScanWindow, -1)
					model := lr629Cost(ext, remoteScanWindow, 4<<10)
					before := rs.snapshot()
					now := time.Now()
					peak := lr648Candidate(t, rs, groups, out)
					candWall := time.Since(now)
					after := rs.snapshot()
					if n, b := after.Gets-before.Gets, after.GetBytes-before.GetBytes; n != model.req || b != model.bytes {
						t.Fatalf("candidate count n=%d/%d bytes=%d/%d", n, model.req, b, model.bytes)
					}
					now = time.Now()
					rp, e := s.remoteRecall(ids, true)
					if e != nil {
						t.Fatal(e)
					}
					stockWall := time.Since(now)
					end := rs.snapshot()
					stockGets, stockBytes := end.Gets-after.Gets, end.GetBytes-after.GetBytes
					if rp.Packs != len(ids) || stockGets <= 0 || stockBytes <= 0 {
						t.Fatalf("actual current recall incomplete packs=%d/%d GETs=%d bytes=%d", rp.Packs, len(ids), stockGets, stockBytes)
					}
					for _, m := range groups {
						for _, p := range m {
							a, e := os.ReadFile(p.path)
							if e != nil {
								t.Fatal(e)
							}
							b, e := os.ReadFile(p.out)
							if e != nil || !bytes.Equal(a, b) {
								t.Fatalf("pack bytes mismatch %s: %v", p.side.ID, e)
							}
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					df38Read(t, dir, want)
					t.Logf("LR648 row %s packs=%d stock_gets=%d candidate_gets=%d stock_bytes=%d candidate_bytes=%d old_model_gets=%d stock_parallel=%d candidate_parallel=%d stock_wall_ms=%.2f candidate_wall_ms=%.2f", name, len(ids), stockGets, model.req, stockBytes, model.bytes, ref.req, remoteRecallPacks, peak, float64(stockWall)/float64(time.Millisecond), float64(candWall)/float64(time.Millisecond))
				})
			}
		}
	}

}
