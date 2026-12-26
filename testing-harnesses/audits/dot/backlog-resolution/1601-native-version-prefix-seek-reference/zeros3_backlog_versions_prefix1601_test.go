package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"testing"
	"time"
)

type versionsMarker1601 struct {
	Truncated bool   `xml:"IsTruncated"`
	Key       string `xml:"NextKeyMarker"`
	ID        string `xml:"NextVersionIdMarker"`
}

func TestBacklogVersionPrefix1601(t *testing.T) {
	defer func() { listVersionSeek1601 = false }()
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
	// Both implementations serve the same fully signed native endpoint and immutable current generation.
	for _, fx := range []struct {
		prefix, delimiter string
		max               int
	}{{"", "/", 1}, {"", "/", 2}, {"", "/", 1000}, {"grp-00/", "/", 3}, {"grp-02/d01/", "", 1000}, {"hidden-only/", "/", 10}, {"unicode-ß/", "/", 1}} {
		run := func(seek bool) ([][]byte, int64, int64, int64, time.Duration) {
			listVersionSeek1601 = seek
			listVersionDecodes1601, listVersionSeeks1601 = 0, 0
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			start := time.Now()
			q := url.Values{"prefix": {fx.prefix}, "delimiter": {fx.delimiter}, "max-keys": {fmt.Sprint(fx.max)}}
			var bodies [][]byte
			for i := 0; i < 10000; i++ {
				r, data, e := cfg.signAndDo(t.Context(), http.MethodGet, "/b?versions&"+q.Encode(), nil, nil)
				if e != nil || r.StatusCode != 200 {
					t.Fatal("native LIST", e, string(data))
				}
				bodies = append(bodies, data)
				var m versionsMarker1601
				if e = xml.Unmarshal(data, &m); e != nil {
					t.Fatal(e)
				}
				if !m.Truncated {
					break
				}
				if m.Key == "" || q.Get("key-marker") == m.Key && q.Get("version-id-marker") == m.ID {
					t.Fatal("pagination not advancing", m)
				}
				q.Set("key-marker", m.Key)
				if m.ID == "" {
					q.Del("version-id-marker")
				} else {
					q.Set("version-id-marker", m.ID)
				}
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			return bodies, listVersionDecodes1601, listVersionSeeks1601, int64(b.TotalAlloc - a.TotalAlloc), elapsed
		}
		want, _, _, _, _ := run(false)
		for _, seek := range []bool{false, true, true, false} {
			got, d, k, a, elapsed := run(seek)
			if len(got) != len(want) {
				t.Fatal("exact page count", fx, len(got), len(want))
			}
			for i := range got {
				if !bytes.Equal(got[i], want[i]) {
					t.Fatal("exact signed XML page", fx, i)
				}
			}
			t.Logf("versions1601 prefix=%q delimiter=%q max=%d seek=%v pages=%d row_decodes=%d seeks=%d alloc=%d ns=%d", fx.prefix, fx.delimiter, fx.max, seek, len(got), d, k, a, elapsed.Nanoseconds())
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
