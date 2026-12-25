package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func groupCPU1175() int64 {
	var x syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &x)
	return x.Utime.Nano() + x.Stime.Nano()
}
func (v *nsView[V]) seekStock1175(k string) {
	// next can return its current row after the table's one-row advance
	// has failed. A seek must not replace that pending read error.
	if v.base.err != nil {
		v.err = v.base.err
		return
	}
	v.base.t.resetIter(v.base, k)
	for _, l := range v.layers {
		l.seek(k)
	}
}

func (s *Store) listObjectsStock1175(bucket, prefix, delimiter, startAfterKey string, maxKeys int) (listObjectsV2Page, error) {
	var page listObjectsV2Page
	lo := nsKey(bucket, prefix)
	from := lo
	if sk := nsKey(bucket, startAfterKey); startAfterKey != "" && sk > lo {
		from = sk
		// A cursor inside a delimiter group resumes after the whole group: a
		// page that emitted a common prefix ends its cursor on it (older
		// cursors name the group's last key, which this equally passes).
		if group, ok := listGroup(startAfterKey, prefix, delimiter); ok {
			end := nsPrefixEnd(group)
			if end == "" {
				return page, nil
			}
			from = nsKey(bucket, end)
		}
	}
	s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return page, errNoSuchBucket
	}
	if maxKeys <= 0 {
		err := s.ns.damaged
		s.mu.Unlock()
		return page, err
	}
	view, release, err := s.nsObjectView(from)
	s.mu.Unlock()
	if err != nil {
		return page, err
	}
	defer release()

	var lastGroup, last string
	haveGroup, folded := false, 0
	for view.next() {
		ck := view.key
		if !bytes.HasPrefix(ck, []byte(lo)) {
			break
		}
		key := ck[len(bucket)+1:]
		if startAfterKey != "" && nsCmpBS(key, startAfterKey) <= 0 {
			continue
		}
		if delimiter != "" {
			if idx := bytes.Index(key[len(prefix):], []byte(delimiter)); idx >= 0 {
				cp := key[:len(prefix)+idx+len(delimiter)]
				if haveGroup && bytes.Equal(cp, []byte(lastGroup)) {
					// Another key folding into the group already emitted: it adds no
					// result unit. Past a few, seek over the rest of the group.
					if folded++; folded == 8 {
						end := nsPrefixEnd(string(cp))
						if end == "" {
							break
						}
						view.seekStock1175(nsKey(bucket, end))
					}
					continue
				}
				if len(page.contents)+len(page.commonPrefixes) >= maxKeys {
					page.truncated = true
					break
				}
				lastGroup = string(cp)
				page.commonPrefixes = append(page.commonPrefixes, lastGroup)
				haveGroup, folded = true, 0
				last = lastGroup
				continue
			}
		}
		if len(page.contents)+len(page.commonPrefixes) >= maxKeys {
			page.truncated = true
			break
		}
		entry, err := view.value()
		if err != nil {
			return listObjectsV2Page{}, s.nsFailed(err)
		}
		k := string(key)
		page.contents = append(page.contents, listedObject{key: k, entry: entry})
		last = k
	}
	if err := s.nsFailed(view.err); err != nil {
		return listObjectsV2Page{}, err
	}
	page.lastConsumedKey = last
	return page, nil
}

func TestBacklogGroupSeek1175(t *testing.T) {
	for _, cache := range []string{"32", "0"} {
		t.Run("cache="+cache, func(t *testing.T) {
			t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", cache)
			widths := []int{4, 9, 12, 32, 256, 1024}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			payload := bytes.Repeat([]byte("owned namespace validation"), 64)
			put := func(k string) {
				t.Helper()
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(payload), true, ingestOptions{size: int64(len(payload))})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, w := range widths {
				p := fmt.Sprintf("w%04d/", w)
				for _, g := range []string{"a", "c", "d"} {
					for i := range w {
						if g == "c" && i%2 == 1 {
							continue
						}
						put(fmt.Sprintf("%s%s/%04d", p, g, i))
					}
				}
				put(p + "leaf0")
				put(p + "leaf1")
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			for _, w := range widths {
				p := fmt.Sprintf("w%04d/", w)
				for i := range w {
					put(fmt.Sprintf("%sb/%04d", p, i))
					if i%2 == 1 {
						put(fmt.Sprintf("%sc/%04d", p, i))
					}
				}
				for i := 0; i < w; i += 8 {
					put(fmt.Sprintf("%sd/%04d", p, i))
				}
				for i := 1; i < w; i += 8 {
					if e = s.DeleteObject("b", fmt.Sprintf("%sd/%04d", p, i)); e != nil {
						t.Fatal(e)
					}
				}
			}
			confirm := func() {
				for _, w := range widths {
					p := fmt.Sprintf("w%04d/", w)
					x, e := s.ListObjectsV2("b", p, "", "", 100000)
					if e != nil || x.truncated || len(x.contents) != 4*w-(w+6)/8+2 {
						t.Fatal("actual flat rows", w, len(x.contents), e)
					}
					for _, k := range []string{p + "leaf0", p + "a/0000", p + "b/0000", p + "c/0000", p + "d/0000"} {
						ent, m, e := s.headServed("b", k)
						if e != nil {
							t.Fatal(e)
						}
						b, e := s.readServedRange(m, 0, ent.size)
						if e != nil || !bytes.Equal(b, payload) {
							t.Fatal("exact source payload", k, e)
						}
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native deep", e, v.Issues)
				}
			}
			type result struct {
				Keys, Groups []string
				Last         string
				Truncated    bool
			}
			norm := func(x listObjectsV2Page) result {
				a := result{Groups: x.commonPrefixes, Last: x.lastConsumedKey, Truncated: x.truncated}
				for _, o := range x.contents {
					a.Keys = append(a.Keys, fmt.Sprintf("%s/%s/%d", o.key, o.entry.etag, o.entry.size))
				}
				return a
			}
			for _, phase := range []string{"mixed-overlay", "consolidated-reopened"} {
				if phase == "consolidated-reopened" {
					if e = s.nsConsolidate(true); e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
				}
				if s.ns.gen == nil || (cache == "0" && s.ns.gen.cache.limit != 0) || (cache == "32" && s.ns.gen.cache.limit == 0) {
					t.Fatal("actual namespace page cache profile mismatch")
				}
				confirm()
				// Signed owned local requests use exact existing token encoding.
				creds := Credentials{AccessKeyID: "LOCAL1175ONLY", SecretAccessKey: "LocalOnlyGroupSeek1175DummySecret"}
				ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
				cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
				for _, w := range widths {
					p := fmt.Sprintf("w%04d/", w)
					for _, maxKeys := range []int{1, 2, 5, 128} {
						for _, start := range []string{"", p + "b/0003", p + "leaf0"} {
							a, e := s.listObjectsStock1175("b", p, "/", start, maxKeys)
							if e != nil {
								t.Fatal(e)
							}
							b, e := s.ListObjectsV2("b", p, "/", start, maxKeys)
							if e != nil || !reflect.DeepEqual(norm(a), norm(b)) {
								t.Fatal("exact LIST page", phase, w, maxKeys, start, e)
							}
							q := url.Values{"list-type": {"2"}, "prefix": {p}, "delimiter": {"/"}, "max-keys": {fmt.Sprint(maxKeys)}}
							if start != "" {
								q.Set("continuation-token", encodeContinuationToken(start))
							}
							r, body, e := cfg.signAndDo(context.Background(), http.MethodGet, "/b?"+q.Encode(), nil, nil)
							if e != nil || r == nil || r.StatusCode != 200 {
								t.Fatal("signed local list", e)
							}
							rec := httptest.NewRecorder()
							h := &packHandles{fds: &s.fds, scratch: true}
							writeListPage(rec, "b", p, "/", q.Get("continuation-token"), "", maxKeys, &a, func(i int) (time.Time, error) {
								at, e := s.manifestCreatedAt(a.contents[i].entry, h)
								if cap(h.buf)+cap(h.out) > 256<<10 {
									h.buf, h.out = nil, nil
								}
								return at, e
							})
							h.close()
							h.buf, h.out = nil, nil
							if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), body) {
								t.Fatal("exact signed local continuation response", phase, w, maxKeys, start)
							}

						}
					}
					// Independent full group/member set + exact continuation progress.
					for _, mode := range []bool{false, true} {
						list := s.ListObjectsV2
						if !mode {
							list = s.listObjectsStock1175
						}
						var found []string
						start := ""
						for j := 0; j < 8; j++ {
							a, e := list("b", p, "/", start, 1)
							if e != nil {
								t.Fatal(e)
							}
							found = append(found, a.commonPrefixes...)
							for _, v := range a.contents {
								found = append(found, v.key)
							}
							if !a.truncated {
								break
							}
							if a.lastConsumedKey <= start {
								t.Fatal("nonadvancing cursor")
							}
							start = a.lastConsumedKey
						}
						want := []string{p + "a/", p + "b/", p + "c/", p + "d/", p + "leaf0", p + "leaf1"}
						sort.Strings(found)
						if !reflect.DeepEqual(want, found) {
							t.Fatal("independent group oracle", mode, w, found)
						}
					}
					if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") == "1" {
						continue
					}
					for rot := range 4 {
						for arm := range 2 {
							mode := (rot+arm)%2 == 1
							list := s.ListObjectsV2
							if !mode {
								list = s.listObjectsStock1175
							}
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							reads := s.ns.gen.reads.Load()
							cpu, at := groupCPU1175(), time.Now()
							for range 32 {
								page, e := list("b", p, "/", "", 128)
								if e != nil || len(page.commonPrefixes) != 4 || len(page.contents) != 2 {
									t.Fatal("complete timing page", e)
								}
							}
							elapsed, used := time.Since(at), groupCPU1175()-cpu
							runtime.ReadMemStats(&b)
							t.Logf("groupseek1175 cache=%s phase=%s width=%d candidate=%t rot=%d cpu=%d wall=%d alloc=%d table_reads=%d", cache, phase, w, mode, rot, used, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, s.ns.gen.reads.Load()-reads)
						}
					}
				}
				ts.Close()
			}
		})
	}
}
