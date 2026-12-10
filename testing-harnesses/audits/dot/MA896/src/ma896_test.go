package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

func ma896CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA896DF64DemandAdmission(t *testing.T) {
	type object struct {
		name string
		kind repKind
		data []byte
	}
	var objs []object
	load := func(n, f string, k repKind) {
		b, e := os.ReadFile("../data/" + f)
		mustOK(t, e)
		objs = append(objs, object{n, k, b})
	}
	sstNames := []string{"wide_plain", "wide_snappy", "curl_curl-8_10_1_4096", "curl_curl-8_15_0_4096", "curl_curl-8_17_0_4096", "nginx_release-1.26.3_4096", "nginx_release-1.28.0_4096", "nginx_release-1.29.4_4096"}
	for _, n := range sstNames {
		load("s-"+n, n+".sst", repKindSST)
	}
	ns := len(objs)
	load("parquet-raw", "wide_plain.parquet", repKindParquet)
	load("parquet-snappy", "wide_snappy.parquet", repKindParquet)
	for i := range 6 {
		objs = append(objs, object{fmt.Sprintf("sqlite-%d", i), repKindSQLite, repTestSQLite(300, 4096, int64(81121+i))})
		car := repTestBlocks(300, 3000, int64(99340+i))
		objs = append(objs, object{fmt.Sprintf("car-%d", i), repKindCAR, repTestCARv2(repTestCAR(car), car)})
	}
	l := newAuthLab(t)
	for _, o := range objs {
		l.put(o.name, o.data)
		root, _, e := l.s.repConstructAt(l.man(o.name), nil, nil, 0, true)
		mustOK(t, e)
		s := l.s.newRepSource(root.Descs, nil)
		call, e := (&repEnv{Src: s, Limits: repProdLimits}).open(root.Rep)
		mustOK(t, e)
		if call.Rep.Kind != o.kind {
			t.Fatalf("%s not native kind %d (got %d)", o.name, o.kind, call.Rep.Kind)
		}
		s.close()
		d := sha256.Sum256(o.data)
		mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(o.data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
	}
	read := func(k, i int) {
		o := objs[k]
		lo := i * (len(o.data) - 4096) / 63
		got := l.read(o.name, byteRange{int64(lo), int64(lo + 4095)})
		if !bytes.Equal(got, o.data[lo:lo+4096]) {
			t.Fatalf("%s/%d differs", o.name, i)
		}
	}
	cred := Credentials{AccessKeyID: "MA896_LOCAL_FIXTURE", SecretAccessKey: "local-generated-fixture-secret-only"}
	sg := testSigner{accessKey: cred.AccessKeyID, secretKey: cred.SecretAccessKey, region: "us-east-1"}
	srv := httptest.NewServer(NewServer(l.s, cred, "us-east-1"))
	defer srv.Close()
	client := srv.Client()
	type check struct {
		req          *http.Request
		body         []byte
		contentRange string
	}
	payload := func(k, idx, n int) check {
		o := objs[k]
		w := min(n, len(o.data)-1)
		lo := (idx * 22961) % (len(o.data) - w)
		rq := mustSignedRequest(t, sg, http.MethodGet, srv.URL+"/b/"+o.name, nil)
		rq.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+w-1))
		return check{rq, o.data[lo : lo+w], fmt.Sprintf("bytes %d-%d/%d", lo, lo+w-1, len(o.data))}
	}
	type observation struct {
		service, total, queue int64
		err                   error
	}
	type task struct {
		idx int
		due time.Time
	}
	stream := func(reqs []check, start time.Time, gap time.Duration, out chan<- []observation) {
		obs := make([]observation, len(reqs))
		items := make(chan task, len(reqs))
		var workers sync.WaitGroup
		for range 2 {
			workers.Add(1)
			go func() {
				defer workers.Done()
				for z := range items {
					a := reqs[z.idx]
					w := time.Now()
					rsp, e := client.Do(a.req)
					if e != nil {
						obs[z.idx].err = e
						continue
					}
					b, e := io.ReadAll(rsp.Body)
					rsp.Body.Close()
					if e != nil {
						obs[z.idx].err = e
						continue
					}
					if !bytes.Equal(b, a.body) || rsp.StatusCode != 206 || rsp.ContentLength != int64(len(a.body)) || rsp.Header.Get("Content-Range") != a.contentRange {
						obs[z.idx].err = fmt.Errorf("signed response differs on %s", a.req.URL.Path)
						continue
					}
					done := time.Now()
					obs[z.idx] = observation{service: done.Sub(w).Microseconds(), total: done.Sub(z.due).Microseconds(), queue: w.Sub(z.due).Microseconds()}
				}
			}()
		}
		for i := range reqs {
			at := start.Add(time.Duration(i) * gap)
			if d := time.Until(at); d > 0 {
				time.Sleep(d)
			}
			items <- task{i, at}
		}
		close(items)
		workers.Wait()
		out <- obs
	}
	percentile := func(xs []observation, axis int, p int) int64 {
		a := make([]int64, len(xs))
		for i, x := range xs {
			mustOK(t, x.err)
			switch axis {
			case 0:
				a[i] = x.service
			case 1:
				a[i] = x.total
			case 2:
				a[i] = x.queue
			}
		}
		sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
		return a[(p*len(a)+99)/100-1]
	}
	for _, capMiB := range []int{8, 16} {
		for _, gap := range []int{1, 3} {
			for _, lane := range []string{"changing", "cyclic"} {
				t.Run(fmt.Sprintf("%d/%dms/%s", capMiB, gap, lane), func(t *testing.T) {
					for r := range 6 {
						for j := range 3 {
							arm := (r + j) % 3
							c := newRepReadCache(int64(capMiB) << 20)
							l.s.rep.rc.Store(c)
							ma896Mode.Store(int32(arm))
							for i := range 8 {
								read(i%2, i)
							}
							read(ns, 2)
							read(ns+1, 5)
							var si, pi []check
							for i := range 48 {
								k := (i + r) % ns
								if lane == "changing" {
									k = 1
									if i >= 24 {
										k = 0
									}
								}
								si = append(si, payload(k, i, 4096))
								pk := ns + (3*i+r)%(len(objs)-ns)
								width := 4096
								if i%4 == 3 {
									width = 65536
								}
								pi = append(pi, payload(pk, i, width))
							}
							runtime.GC()
							var mm, zz runtime.MemStats
							runtime.ReadMemStats(&mm)
							native, h, m := l.s.rep.rangeReads.Load(), ma896Hits.Load(), ma896Misses.Load()
							at := time.Now().Add(3 * time.Millisecond)
							sOut, pOut := make(chan []observation, 1), make(chan []observation, 1)
							cpu := ma896CPU()
							go stream(si, at, time.Duration(gap)*time.Millisecond, sOut)
							go stream(pi, at, time.Duration(gap)*time.Millisecond, pOut)
							ss, pp := <-sOut, <-pOut
							dc := ma896CPU() - cpu
							runtime.ReadMemStats(&zz)
							if len(ss) != 48 || len(pp) != 48 || l.s.rep.rangeReads.Load()-native != 96 || (arm != 0 && ma896Hits.Load()-h+ma896Misses.Load()-m != 48) {
								t.Fatal("fixed offer or native coverage differ")
							}
							for _, v := range ss {
								mustOK(t, v.err)
							}
							for _, v := range pp {
								mustOK(t, v.err)
							}
							c.mu.Lock()
							total := c.cost
							var plan int64
							for _, e := range c.derived {
								if _, ok := e.v.(*repSSRecipe); ok {
									plan += e.cost
								}
							}
							reps := len(c.reps)
							c.mu.Unlock()
							if total > int64(capMiB)<<20 || plan > int64(capMiB)<<18 {
								t.Fatal("cache budget crossed")
							}
							t.Logf("MA896 cap=%d gap=%d lane=%s r=%d arm=%d cpu=%d B=%d peer_s50=%d peer_s95=%d peer_t50=%d peer_t95=%d peer_q95=%d sst_s50=%d sst_s95=%d sst_t50=%d sst_t95=%d sst_q95=%d hits=%d plan=%d reps=%d", capMiB, gap, lane, r, arm, dc, zz.TotalAlloc-mm.TotalAlloc, percentile(pp, 0, 50), percentile(pp, 0, 95), percentile(pp, 1, 50), percentile(pp, 1, 95), percentile(pp, 2, 95), percentile(ss, 0, 50), percentile(ss, 0, 95), percentile(ss, 1, 50), percentile(ss, 1, 95), percentile(ss, 2, 95), ma896Hits.Load()-h, plan, reps)
						}
					}
				})
			}
		}
	}
	ma896Mode.Store(0)
}
