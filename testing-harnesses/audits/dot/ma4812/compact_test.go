package inventory

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

type summary struct {
	SnapshotID   string    `json:"snapshot_id"`
	CreatedAt    time.Time `json:"created_at"`
	SourceBucket string    `json:"source_bucket"`
	SourcePrefix string    `json:"source_prefix"`
	ObjectCount  int       `json:"object_count"`
	LogicalBytes int64     `json:"logical_bytes"`
}
type entry struct {
	Key            string `json:"key"`
	ManifestUUID   string `json:"manifest_uuid"`
	ManifestSHA256 string `json:"manifest_sha256"`
	Size           int64  `json:"size"`
	ETag           string `json:"etag"`
	ContentType    string `json:"content_type"`
}
type show struct {
	summary
	Entries []entry `json:"entries,omitempty"`
}
type inventory struct {
	summary
	Keys []string
}

// Exact pinned owner's bounded response assembly, not io.ReadAll.
var errPeerResponseTooLarge = errors.New("peer response exceeds its size limit")

const inventoryWireLimit = 4 * 256 * 1024 * 1024

func readPeerBody(resp *http.Response, limit int64) ([]byte, error) {
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("%w (%d > %d bytes)", errPeerResponseTooLarge, resp.ContentLength, limit)
	}
	// DF59 (D59-T): chunks that double up to the bound, at most limit+1 bytes in
	// all, so a refused answer costs about the limit and is never concatenated; a
	// complete answer is copied once into an exact slice (a single chunk, such as
	// a declared length with its spare byte for EOF, is returned as is).
	// io.ReadAll over a LimitReader allocated about 2.4x the limit to refuse an
	// endless answer (4.9x in race builds).
	size := int64(512)
	if resp.ContentLength >= 0 {
		size = resp.ContentLength + 1
	}
	var chunks [][]byte
	var total int64 // bytes in chunks
	b := make([]byte, 0, min(size, limit+1))
	for {
		if len(b) == cap(b) {
			chunks, total = append(chunks, b), total+int64(len(b))
			b = make([]byte, 0, min(2*int64(cap(b)), limit+1-total))
		}
		n, err := resp.Body.Read(b[len(b):cap(b)])
		b = b[:len(b)+n]
		if err != nil && err != io.EOF {
			return nil, err
		}
		if total+int64(len(b)) > limit {
			return nil, fmt.Errorf("%w (%d bytes)", errPeerResponseTooLarge, limit)
		}
		if err == io.EOF {
			if chunks == nil {
				return b, nil
			}
			out := make([]byte, 0, total+int64(len(b)))
			for _, c := range chunks {
				out = append(out, c...)
			}
			return append(out, b...), nil
		}
	}
}

func full(r io.Reader, declared ...int64) (show, error) {
	n := int64(-1)
	if len(declared) > 0 {
		n = declared[0]
	}
	b, e := readPeerBody(&http.Response{Body: io.NopCloser(r), ContentLength: n}, inventoryWireLimit)
	if e != nil {
		return show{}, e
	}
	var out show
	e = json.Unmarshal(b, &out)
	return out, e
}

// This only accepts the local server's canonical top-level shape. No caller
// consumes an entry until the complete typed response has been accepted.
func keys(r io.Reader) (inventory, error) { return keysLimit(r, inventoryWireLimit) }

func keysLimit(r io.Reader, limit int64) (inventory, error) {
	bound := &io.LimitedReader{R: r, N: limit + 1}
	d := json.NewDecoder(bound)
	tok, e := d.Token()
	if e != nil || tok != json.Delim('{') {
		return inventory{}, fmt.Errorf("canonical object expected: %v", e)
	}
	var out inventory
	want := []string{"snapshot_id", "created_at", "source_bucket", "source_prefix", "object_count", "logical_bytes"}
	values := []any{&out.SnapshotID, &out.CreatedAt, &out.SourceBucket, &out.SourcePrefix, &out.ObjectCount, &out.LogicalBytes}
	for i, id := range want {
		tok, e = d.Token()
		if e != nil || tok != id {
			return inventory{}, fmt.Errorf("not canonical summary %s: %v", id, e)
		}
		if e = d.Decode(values[i]); e != nil {
			return inventory{}, e
		}
	}
	if d.More() {
		tok, e = d.Token()
		if e != nil || tok != "entries" {
			return inventory{}, fmt.Errorf("not canonical entries: %v", e)
		}
		tok, e = d.Token()
		if e != nil || tok != json.Delim('[') {
			return inventory{}, fmt.Errorf("not a canonical array: %v", e)
		}
		out.Keys = make([]string, 0, min(max(out.ObjectCount, 0), 8192))
		for d.More() {
			var value entry
			if e = d.Decode(&value); e != nil {
				return inventory{}, e
			}
			out.Keys = append(out.Keys, value.Key)
		}
		tok, e = d.Token()
		if e != nil || tok != json.Delim(']') {
			return inventory{}, fmt.Errorf("entries not closed: %v", e)
		}
	}
	tok, e = d.Token()
	if e != nil || tok != json.Delim('}') || len(out.Keys) != out.ObjectCount {
		return inventory{}, fmt.Errorf("summary/entries mismatch: %v", e)
	}
	if tok, e = d.Token(); e != io.EOF || bound.N <= 0 {
		return inventory{}, fmt.Errorf("not at EOF: %v %v", tok, e)
	}
	return out, nil
}
func makeFixture(t *testing.T, n int) (string, summary) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "response.json")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sum := summary{SnapshotID: "01234567-89ab-7000-8000-0123456789ab", CreatedAt: time.Unix(1712340000, 7).UTC(), SourceBucket: "bucket", SourcePrefix: "prefix", ObjectCount: n, LogicalBytes: int64(n) * 19}
	fields, e := json.Marshal(sum)
	if e != nil {
		t.Fatal(e)
	}
	if n == 0 {
		if _, e = f.Write(fields); e != nil {
			t.Fatal(e)
		}
		return path, sum
	}
	if _, e = f.Write(fields[:len(fields)-1]); e != nil {
		t.Fatal(e)
	}
	if _, e = io.WriteString(f, ",\"entries\":["); e != nil {
		t.Fatal(e)
	}
	enc := json.NewEncoder(f)
	for i := range n {
		if i > 0 {
			if _, e = io.WriteString(f, ","); e != nil {
				t.Fatal(e)
			}
		}
		id := fmt.Sprintf("prefix/n%09d/é <p>& \\ \"q\"", i)
		obj := entry{Key: id, ManifestUUID: "01234567-89ab-7000-8000-0123456789ac", ManifestSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(id))), Size: 19, ETag: strings.Repeat("a", 32), ContentType: "text/plain"}
		if e = enc.Encode(obj); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = io.WriteString(f, "]}"); e != nil {
		t.Fatal(e)
	}
	return path, sum
}
func keyDigest(n int, get func(int) string) [32]byte {
	h := sha256.New()
	for i := range n {
		key := get(i)
		io.WriteString(h, strconv.Itoa(len(key)))
		io.WriteString(h, ":")
		io.WriteString(h, key)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

var sink any

func TestMA4812CanonicalInventory(t *testing.T) {
	for _, n := range []int{0, 7} {
		p, _ := makeFixture(t, n)
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		all, e := full(bytes.NewReader(raw))
		if e != nil {
			t.Fatal(e)
		}
		compact, e := keys(bytes.NewReader(raw))
		if e != nil {
			t.Fatal(e)
		}
		if compact.summary != all.summary || len(compact.Keys) != len(all.Entries) {
			t.Fatal("result differs")
		}
		for i, k := range compact.Keys {
			if k != all.Entries[i].Key {
				t.Fatal("different key", i)
			}
		}
		for _, bad := range [][]byte{raw[:len(raw)-1], append(bytes.Clone(raw), '1')} {
			if _, e = keys(bytes.NewReader(bad)); e == nil {
				t.Fatal("accepted premature response")
			}
			if _, e = full(bytes.NewReader(bad)); e == nil {
				t.Fatal("incorrect oracle")
			}
		}
		if _, e = keysLimit(bytes.NewReader(raw), int64(len(raw))); e != nil {
			t.Fatalf("exact byte limit: %v", e)
		}
		if _, e = keysLimit(bytes.NewReader(raw), int64(len(raw)-1)); e == nil {
			t.Fatal("accepted over-limit canonical response")
		}
		if n != 0 {
			j := bytes.LastIndex(raw, []byte("\"size\":19"))
			if j < 0 {
				t.Fatal("missing typed row")
			}
			bad := append(bytes.Clone(raw[:j]), bytes.Replace(raw[j:], []byte("\"size\":19"), []byte("\"size\":\"bad\""), 1)...)
			if _, e = keys(bytes.NewReader(bad)); e == nil {
				t.Fatal("discarded field did not type-check")
			}
			if _, e = full(bytes.NewReader(bad)); e == nil {
				t.Fatal("incorrect typed oracle")
			}
		}
		mixed := append([]byte("{\"source_bucket\":\"earlier\","), raw[1:]...)
		if _, e = keys(bytes.NewReader(mixed)); e == nil {
			t.Fatal("canonical path accepted a duplicate field")
		}
		all, e = full(bytes.NewReader(mixed))
		if e != nil || all.SourceBucket != "bucket" {
			t.Fatalf("stock last-field behavior changed: %v", e)
		}
	}
}
func TestMA4812InventoryFootprint(t *testing.T) {
	defer func() { sink = nil }()
	for _, n := range []int{40000, 150000} {
		p, want := makeFixture(t, n)
		size, e := os.Stat(p)
		if e != nil {
			t.Fatal(e)
		}
		var expect [32]byte
		for trial := range 4 {
			for k := range 5 {
				arm := (trial + k) % 5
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
				if arm == 1 || arm == 4 {
					var input io.Reader = f
					if arm == 4 {
						// Lower-risk architecture: retain the existing response
						// read and use the same bytes for any stock fallback.
						material, err := readPeerBody(&http.Response{Body: io.NopCloser(f), ContentLength: size.Size()}, inventoryWireLimit)
						if err != nil {
							t.Fatal(err)
						}
						input = bytes.NewReader(material)
					}
					inv, e := keys(input)
					if e != nil || inv.summary != want || len(inv.Keys) != n {
						t.Fatalf("keys parity %v", e)
					}
					sink = inv
					get = func(i int) string { return inv.Keys[i] }
				} else {
					length := int64(-1)
					if arm == 3 {
						length = size.Size()
					}
					sh, e := full(f, length)
					if e != nil || sh.summary != want || len(sh.Entries) != n {
						t.Fatalf("stock parity %v", e)
					}
					sink = sh
					get = func(i int) string { return sh.Entries[i].Key }
				}
				elapsed := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				f.Close()
				digest := keyDigest(n, get)
				if expect == [32]byte{} {
					expect = digest
				}
				if digest != expect {
					t.Fatal("ordered key digests differ")
				}
				get = nil
				runtime.GC()
				runtime.ReadMemStats(&c)
				t.Logf("MA4812 n=%d round=%d arm=%d wire=%d decode_ns=%d heap_allocated=%d retained_delta=%d keysha=%x",
					n, trial, arm, size.Size(), elapsed, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc), digest)
				runtime.KeepAlive(sink)
			}
		}
	}
}
