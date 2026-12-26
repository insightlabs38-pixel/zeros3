package main

import (
	"bytes"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogVersionPrefix1605(t *testing.T) {

	owner, e := os.ReadFile("/tmp/zs-base199/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	put := func(k string, v int) {
		at := (v * 7919) % (len(owner) - 88)
		if _, e = s.PutObject("b", k, owner[at:at+88], "", nil); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 128; i++ {
		k := fmt.Sprintf("hidden-only/f%04d", i)
		put(k, i)
		put(k, i+1)
		if _, e = s.deleteObject("b", k, nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.KeepVersions("b"); e != nil {
		t.Fatal(e)
	}
	cred := Credentials{AccessKeyID: "LOCAL1601", SecretAccessKey: "OwnedVersionPrefixReferenceOnly"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}
	for g := 0; g < 4; g++ {
		for i := 0; i < 1024; i++ {
			k := fmt.Sprintf("grp-%02d/d%02d/f%04d", g, i%8, i)
			for j := 0; j < 3; j++ {
				put(k, g*3072+i*3+j)
			}
			if i%127 == 0 {
				r, b, e := cfg.signAndDo(t.Context(), http.MethodDelete, "/b/"+k, nil, nil)
				if e != nil || r.StatusCode != 204 {
					t.Fatal("native marker", e, string(b))
				}
			}
		}
	}
	for _, k := range []string{"alpha", "omega", "grp-04/tiny", "unicode-ß/one", "unicode-ß/二", "unicode-ß/二/child"} {
		put(k, len(k))
		put(k, len(k)+1)
	}
	// Actual durable checkpoint and reopen retains both namespace streams.
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal("publish native namespace", e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(s.root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, fx := range []struct {
		prefix, delimiter string
		max               int
	}{{"", "/", 1}, {"", "/", 2}, {"", "/", 1000}, {"grp-00/", "/", 3}, {"grp-02/d01/", "", 1000}, {"hidden-only/", "/", 10}, {"unicode-ß/", "/", 1}} {
		run := func(stock bool) ([]listVersionsPage, int64, time.Duration) {
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			start := time.Now()
			var out []listVersionsPage
			var key, id string
			for j := 0; j < 10000; j++ {
				var p listVersionsPage
				var versions bool
				var e error
				if stock {
					p, versions, e = s.listVersionsStock1605("b", fx.prefix, fx.delimiter, key, id, fx.max)
				} else {
					p, versions, e = s.listVersions("b", fx.prefix, fx.delimiter, key, id, fx.max)
				}
				if e != nil || !versions {
					t.Fatal("native versions", e)
				}
				out = append(out, p)
				if !p.truncated {
					break
				}
				last := p.items[len(p.items)-1]
				oldKey, oldID := key, id
				key, id = last.key, ""
				if !last.prefix {
					id = last.e.manifestUUID
				}
				if key == oldKey && id == oldID {
					t.Fatal("no advance")
				}
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			return out, int64(b.TotalAlloc - a.TotalAlloc), elapsed
		}
		want, _, _ := run(true)
		for _, old := range []bool{true, false, false, true} {
			got, a, elapsed := run(old)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("exact native pages", fx, len(got), len(want))
			}
			t.Logf("versions1605 prefix=%q delimiter=%q max=%d stock=%v pages=%d alloc=%d ns=%d", fx.prefix, fx.delimiter, fx.max, old, len(got), a, elapsed.Nanoseconds())
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}

func (s *Store) listVersionsStock1605(bucket, prefix, delimiter, keyMarker, idMarker string, maxKeys int) (page listVersionsPage, versions bool, err error) {
	lo := nsKey(bucket, prefix)
	from := lo
	if keyMarker != "" {
		from = max(lo, nsKey(bucket, keyMarker))
		if group, ok := listGroup(keyMarker, prefix, delimiter); ok {
			end := nsPrefixEnd(group)
			if from = nsKey(bucket, end); end == "" {
				from = "\xff" // behind every key
			}
		}
	}
	s.mu.Lock()
	b := s.buckets[bucket]
	if b == nil {
		s.mu.Unlock()
		return page, false, errNoSuchBucket
	}
	versions = b.versions
	objs, release, err := s.nsObjectView(from)
	var hist *nsView[[]*historyVersionEntry]
	if err == nil {
		defer release()
		if versions {
			if hist, release, err = s.nsHistoryView(from); err == nil {
				defer release()
			}
		}
	}
	s.mu.Unlock()
	if err != nil || maxKeys <= 0 {
		return page, versions, err
	}
	below := []byte(lo)
	haveObj := objs.next() && bytes.HasPrefix(objs.key, below)
	haveHist := hist != nil && hist.next() && bytes.HasPrefix(hist.key, below)
	lastGroup, grouped := "", false
	for !page.truncated && (haveObj || haveHist) {
		order := 0 // which of the views is at the next key
		if !haveHist {
			order = -1
		} else if !haveObj {
			order = 1
		} else {
			order = bytes.Compare(objs.key, hist.key)
		}
		var cur *objectEntry
		var rows []*historyVersionEntry
		var key string
		if order <= 0 {
			key = string(objs.key[len(bucket)+1:])
			if cur, err = objs.value(); err != nil {
				return page, versions, s.nsFailed(err)
			}
		}
		if order >= 0 {
			key = string(hist.key[len(bucket)+1:])
			if rows, err = hist.value(); err != nil {
				return page, versions, s.nsFailed(err)
			}
		}
		add := func(v listedVersion) {
			if page.truncated = len(page.items) == maxKeys; !page.truncated {
				page.items = append(page.items, v)
			}
		}
		if group, ok := listGroup(key, prefix, delimiter); ok {
			if (cur != nil || versionNewest(rows) != nil) && !(grouped && group == lastGroup) {
				add(listedVersion{key: group, prefix: true})
				lastGroup, grouped = group, true
			}
		} else if key != keyMarker || idMarker != "" {
			id, newest, behind := "", versionNewest(rows), int64(math.MaxInt64)
			if cur != nil {
				id, newest = cur.manifestUUID, nil
			}
			if key == keyMarker {
				if id == idMarker || !versions {
					cur = nil
				} else if i := versionIndex(rows, idMarker, true); i >= 0 {
					rows, cur = rows[:i], nil
				} else { // deleted since, as by a client that lists in order to delete: go on with what is not younger
					behind = versionMinted(idMarker)
				}
			}
			if cur != nil && versionMinted(id) <= behind {
				add(listedVersion{key: key, e: cur, latest: true})
			}
			for _, e := range slices.Backward(rows) {
				if page.truncated {
					break
				}
				if versionShown(e) && e.versionID != id && versionMinted(e.versionID) <= behind {
					add(listedVersion{key: key, e: versionEntry(e), marker: versionMarker(e), latest: e == newest && versionMarker(e)})
				}
			}
		}
		if order <= 0 {
			haveObj = objs.next() && bytes.HasPrefix(objs.key, below)
		}
		if order >= 0 {
			haveHist = hist.next() && bytes.HasPrefix(hist.key, below)
		}
	}
	err = objs.err
	if hist != nil {
		err = cmp.Or(err, hist.err)
	}
	return page, versions, s.nsFailed(err)
}
