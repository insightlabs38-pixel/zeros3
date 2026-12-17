package inventory

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

// These fields are not consumed by snapshot enumeration. The ordinary
// Unmarshal pre-scans for well-formed JSON; the hook validates the
// field's JSON kind without allocating a string the caller won't use.
type ignoredRowString struct{}

func (*ignoredRowString) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && (b[0] == '"' || bytes.Equal(b, []byte("null"))) {
		return nil
	}
	return fmt.Errorf("row string has the wrong JSON type")
}

type keyRow struct {
	Key            string           `json:"key"`
	ManifestUUID   ignoredRowString `json:"manifest_uuid"`
	ManifestSHA256 ignoredRowString `json:"manifest_sha256"`
	ETag           ignoredRowString `json:"etag"`
	ContentType    ignoredRowString `json:"content_type"`
	Size           int64            `json:"size"`
}
type keyReply struct {
	summary
	Entries []keyRow `json:"entries,omitempty"`
}

func compactBuffered(r io.Reader, n int64) (keyReply, error) {
	b, e := readPeerBody(&http.Response{Body: io.NopCloser(r), ContentLength: n}, inventoryWireLimit)
	if e != nil {
		return keyReply{}, e
	}
	var out keyReply
	e = json.Unmarshal(b, &out)
	if e != nil {
		// Preserve the precise existing error and fallback behavior over
		// the SAME bytes without a second fetch or a partially applied list.
		var stock show
		if old := json.Unmarshal(b, &stock); old != nil {
			return keyReply{}, old
		}
		out = keyReply{summary: stock.summary}
		if stock.Entries != nil {
			out.Entries = make([]keyRow, 0, len(stock.Entries))
		}
		for _, r := range stock.Entries {
			out.Entries = append(out.Entries, keyRow{Key: r.Key, Size: r.Size})
		}
	}
	return out, nil
}
func TestMA4814BufferedCompatibility(t *testing.T) {
	p, _ := makeFixture(t, 17)
	normal, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	variants := [][]byte{
		normal,
		append(bytes.Clone(normal), '0'),
		normal[:len(normal)-1],
		bytes.Replace(normal, []byte("\"etag\":\"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\""), []byte("\"etag\":null"), 1),
		bytes.Replace(normal, []byte("\"etag\":\"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\""), []byte("\"etag\":{\"nested\":1}"), 1),
		bytes.Replace(normal, []byte("\"size\":19"), []byte("\"size\":19.5"), 1),
		append([]byte("{\"object_count\":0,\"UNKNOWN\":{\"valid\":true},"), normal[1:]...),
		[]byte(`{"entries":[{"key":"one","etag":"unused"}],"entries":[{"size":19}]}`),
		[]byte(`{"entries":[{"key":"one","etag":{}, "etag":"later"}]}`),
		[]byte(`{"entries":null}`),
		[]byte(`null`),
	}
	for i, b := range variants {
		sh, e0 := full(bytes.NewReader(b), int64(len(b)))
		compact, e1 := compactBuffered(bytes.NewReader(b), int64(len(b)))
		if fmt.Sprint(e0) != fmt.Sprint(e1) {
			t.Fatalf("error changed case %d: %v / %v", i, e0, e1)
		}
		if e0 != nil {
			continue
		}
		if sh.summary != compact.summary || len(sh.Entries) != len(compact.Entries) ||
			reflect.ValueOf(sh.Entries).IsNil() != reflect.ValueOf(compact.Entries).IsNil() {
			t.Fatalf("structure differs on case %d", i)
		}
		for j, r := range sh.Entries {
			if r.Key != compact.Entries[j].Key || r.Size != compact.Entries[j].Size {
				t.Fatalf("row differs %d/%d", i, j)
			}
		}
	}
}
func TestMA4814BufferedFootprint(t *testing.T) {
	defer func() { sink = nil }()
	for _, n := range []int{40000, 150000} {
		p, want := makeFixture(t, n)
		fstat, e := os.Stat(p)
		if e != nil {
			t.Fatal(e)
		}
		var expect [32]byte
		for trial := range 4 {
			for k := range 3 {
				arm := (trial + k) % 3
				f, e := os.Open(p)
				if e != nil {
					t.Fatal(e)
				}
				sink = nil
				runtime.GC()
				var a, b, c runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var get func(int) string
				if arm == 1 {
					got, e := compactBuffered(f, fstat.Size())
					if e != nil || got.summary != want || len(got.Entries) != n {
						t.Fatalf("compact: %v", e)
					}
					sink = got
					get = func(i int) string { return got.Entries[i].Key }
				} else {
					got, e := full(f, fstat.Size())
					if e != nil || got.summary != want || len(got.Entries) != n {
						t.Fatalf("stock: %v", e)
					}
					sink = got
					get = func(i int) string { return got.Entries[i].Key }
				}
				elapsed := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				f.Close()
				dg := keyDigest(n, get)
				get = nil
				if expect == [32]byte{} {
					expect = dg
				}
				if dg != expect {
					t.Fatal("key digest changed")
				}
				runtime.GC()
				runtime.ReadMemStats(&c)
				t.Logf("MA4814 n=%d round=%d arm=%d wire=%d decode_ns=%d heap_allocated=%d retained_delta=%d keysha=%x",
					n, trial, arm, fstat.Size(), elapsed, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc), dg)
				runtime.KeepAlive(sink)
			}
		}
	}
}
