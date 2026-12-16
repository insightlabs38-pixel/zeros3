package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

const ma4254Key = "evidence/trajectory.safetensors"

func ma4254Record(t *testing.T, s *Store, expected []byte) string {
	t.Helper()
	_, m, e := s.HeadObject("b", ma4254Key)
	mustOK(t, e)
	id := sha256.Sum256(expected)
	if m.ObjectSHA256 != fmt.Sprintf("%x", id) {
		t.Fatal("frozen object drift")
	}
	r, e := s.authLoad(id)
	mustOK(t, e)
	if r == nil || r.Form != authFormDelta {
		t.Fatal("frozen body lost its typed delta")
	}
	c := s.newAuthBgCtx()
	yes := authZN7IsContainer(c, r)
	c.close()
	if !yes {
		t.Fatal("frozen body is not numeric ZN7")
	}
	serial, e := json.Marshal(r)
	mustOK(t, e)
	if len(r.Bases) == 0 || len(r.Pieces) == 0 {
		t.Fatal("missing declared dependency")
	}
	return fmt.Sprintf("%x", sha256.Sum256(serial))
}
func TestMA4254Freeze(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	for _, family := range []string{"pythia", "olmo"} {
		t.Run(family, func(t *testing.T) {
			vs, _ := ma4254Fixtures(t, os.Getenv("ZEROS3_MA4254_DIR"), family)
			path := filepath.Join(os.Getenv("ZEROS3_MA4254_STORES"), family)
			mustOK(t, os.Mkdir(path, 0700))
			l := &authLab{t: t, dir: path, want: map[string][]byte{}}
			l.open()
			defer l.close()
			mustOK(t, l.s.CreateBucket("b"))
			for _, v := range vs {
				l.put(ma4254Key, v)
			}
			l.reclaim()
			p := df110ZN7Policy(false)
			p.noPlanCache = true
			rep, e := l.s.AuthorityOptimize(context.Background(), p)
			mustOK(t, e)
			if rep.Failed != 0 || rep.Nodes != 3 {
				t.Fatalf("bad owner plan %+v", rep)
			}
			l.reclaim()
			old, _, e := l.s.ListVersions("b", ma4254Key)
			mustOK(t, e)
			if len(old) != 2 {
				t.Fatal("missing archived roots")
			}
			_, _, e = l.s.RestoreObjectVersion("b", ma4254Key, old[1].versionID)
			mustOK(t, e)
			record := ma4254Record(t, l.s, vs[1])
			l.verifyOK("frozen reader benchmark")
			got := l.read(ma4254Key, byteRange{0, int64(len(vs[1])) - 1})
			if !bytes.Equal(got, vs[1]) {
				t.Fatal("frozen fixture did not verify")
			}
			mustOK(t, os.WriteFile(path+".record.sha256", []byte(record+"\n"), 0600))
			t.Logf("MA4254 frozen %s record=%s", family, record)
		})
	}
}

type ma4254Writer struct {
	h       http.Header
	want    []byte
	n, code int
	ok      bool
	first   func()
}

func (w *ma4254Writer) Header() http.Header  { return w.h }
func (w *ma4254Writer) WriteHeader(code int) { w.code = code }
func (w *ma4254Writer) Write(p []byte) (int, error) {
	if w.first != nil {
		fn := w.first
		w.first = nil
		fn()
	}

	if w.n > len(w.want) || len(p) > len(w.want)-w.n || !bytes.Equal(p, w.want[w.n:w.n+len(p)]) {
		w.ok = false
	}
	w.n += len(p)
	return len(p), nil
}
func ma4254Time(t *testing.T) int64 {
	t.Helper()
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA4254Replay(t *testing.T) {
	for _, family := range []string{"pythia", "olmo"} {
		t.Run(family, func(t *testing.T) {
			vs, header := ma4254Fixtures(t, os.Getenv("ZEROS3_MA4254_DIR"), family)
			raw := vs[1]
			path := filepath.Join(os.Getenv("ZEROS3_MA4254_STORES"), family)
			b, e := os.ReadFile(path + ".record.sha256")
			mustOK(t, e)
			for _, mib := range []int{0, 32} {
				for _, workers := range []int{1, 8, 32} {
					for _, width := range []int{4096, 128 << 10, 512 << 10, len(raw)} {
						if workers == 32 && width == len(raw) {
							continue
						}

						tag := fmt.Sprintf("%d-%d-%d", mib, workers, width)
						t.Run(tag, func(t *testing.T) {
							t.Setenv("ZEROS3_CHUNK_CACHE_MIB", fmt.Sprint(mib))
							l := &authLab{t: t, dir: path, want: map[string][]byte{}}
							l.open()
							defer l.close()
							l.s.SetAuthorityCache(0)
							l.s.SetWindowCache(0)
							if ma4254Record(t, l.s, raw)+"\n" != string(b) {
								t.Fatal("different authority record")
							}
							srv, signer := newTestServerAndSignerFor(t, l.s)
							type request struct {
								req  *http.Request
								want []byte
								code int
							}
							makeRequest := func(j int) request {
								lo := 0
								if width < len(raw) {
									lo = (j*109881 + header - 3) % (len(raw) - width + 1)
								}
								req := mustSignedRequest(t, signer, http.MethodGet, "http://test.invalid/b/"+ma4254Key, nil)
								req.RequestURI = req.URL.RequestURI()
								code := 200
								if width < len(raw) {
									req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+width-1))
									code = 206
								}
								return request{req, raw[lo : lo+width], code}
							}
							exact := func(r request, first func()) bool {
								w := ma4254Writer{h: make(http.Header), want: r.want, ok: true, first: first}
								srv.ServeHTTP(&w, r.req)
								return w.ok && w.code == r.code && w.n == width
							}
							// Clock/pool warm-up is separate from measurement for all cache conditions.
							for j := range 8 {
								if !exact(makeRequest(j), nil) {
									t.Fatal("signed setup differs", j)
								}
							}
							n := max(16, workers)
							if testRace {
								n = workers
							}
							requests := make([]request, n)
							for i := range requests {
								requests[i] = makeRequest(i)
							}
							runtime.GC()
							var before, after runtime.MemStats
							runtime.ReadMemStats(&before)
							stamp := ma4254Time(t)
							started := time.Now()
							var group sync.WaitGroup
							for worker := range workers {
								group.Add(1)
								go func(w int) {
									defer group.Done()
									for j := w; j < n; j += workers {
										if !exact(requests[j], nil) {
											t.Errorf("signed timed replay differs %d", j)
										}
									}
								}(worker)
							}
							group.Wait()
							ns := time.Since(started)
							cpu := ma4254Time(t) - stamp
							runtime.ReadMemStats(&after)
							if ma4254Record(t, l.s, raw)+"\n" != string(b) {
								t.Fatal("authority record changed during replay")
							}
							t.Logf("MA4254 replay family=%s cache=%d workers=%d width=%d requests=%d cpu_ns=%d elapsed_ns=%d alloc_bytes=%d alloc_count=%d", family, mib, workers, width, n, cpu, ns.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
							if width == 512<<10 && !testRace {
								// The lifetime lane deliberately blocks writes, separate from timing above.
								queued := make([]request, workers)
								for i := range queued {
									queued[i] = makeRequest(i)
								}
								arrived := make(chan struct{}, workers)
								released := make(chan struct{})
								defer func() {
									select {
									case <-released:
									default:
										close(released)
									}
									group.Wait()
								}()
								runtime.GC()
								var start, live runtime.MemStats
								runtime.ReadMemStats(&start)
								for i := range queued {
									group.Add(1)
									go func(r request) {
										defer group.Done()
										if !exact(r, func() { arrived <- struct{}{}; <-released }) {
											t.Error("retained body differs")
										}
									}(queued[i])
								}
								timer := time.NewTimer(15 * time.Second)
								defer timer.Stop()
								for range queued {
									select {
									case <-arrived:
									case <-timer.C:
										t.Fatal("missing first write for retained heap sample")
									}
								}
								runtime.GC()
								runtime.ReadMemStats(&live)
								close(released)
								group.Wait()
								t.Logf("MA4254 retain family=%s cache=%d workers=%d live_heap_delta=%d", family, mib, workers, int64(live.HeapAlloc)-int64(start.HeapAlloc))
							}

						})
					}
				}
			}
		})
	}
}
