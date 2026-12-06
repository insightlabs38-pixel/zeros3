package resume

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

const page81 = 16 << 10
const etagA81 = "\"local-revision-a\""
const etagB81 = "\"local-revision-b\""

type origin81 struct {
	payload     []byte
	cuts        []int
	variant     string
	calls, wire atomic.Int64
}

func (o *origin81) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" || r.URL.Path != "/pack" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	i := int(o.calls.Add(1)) - 1
	var lo, hi int
	n, e := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &lo, &hi)
	if e != nil || n != 2 || lo < 0 || hi < lo || hi >= len(o.payload) {
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return
	}
	tag := etagA81
	switch o.variant {
	case "weak":
		tag = "W/" + etagA81
	case "missing":
		tag = ""
	case "changed":
		if i > 0 {
			tag = etagB81
		}
	case "unconfirmed":
		if i > 0 {
			tag = ""
		}
	}
	if c := r.Header.Get("If-Match"); c != "" && c != tag && o.variant != "unconfirmed" {
		w.WriteHeader(http.StatusPreconditionFailed)
		return
	}
	w.Header().Set("ETag", tag)
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", lo, hi, len(o.payload)))
	w.Header().Set("Content-Length", fmt.Sprint(hi-lo+1))
	w.WriteHeader(http.StatusPartialContent)
	if i < len(o.cuts) && o.cuts[i] >= 0 {
		hi = min(hi, lo+o.cuts[i]-1)
	}
	if hi >= lo {
		source := o.payload[lo : hi+1]
		if i > 0 && o.variant == "new-bytes" {
			source = bytes.Clone(source)
			for j := range source {
				source[j] ^= 7
			}
		}
		k, _ := w.Write(source)
		o.wire.Add(int64(k))
	}
}

func strongFixture81(etag string) bool {
	return etag == etagA81 || etag == etagB81 // fixture-only: named known revision tokens
}

func read81(client *http.Client, url string, size, offset, length int, allowConditional bool, want [32]byte) (int, error) {
	if offset < 0 || length <= 0 || offset+length > size {
		return 0, fmt.Errorf("invalid fixture geometry")
	}
	got := make([]byte, length)
	var scratch [page81]byte
	done := 0
	etag := ""
	saved := 0
	for attempt := 0; attempt < 4; attempt++ {
		resumed := attempt > 0 && allowConditional && strongFixture81(etag) && done > 0
		start := offset
		if resumed {
			start += done
		}
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return saved, err
		}
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, offset+length-1))
		if resumed {
			req.Header.Set("If-Match", etag)
		}
		resp, err := client.Do(req)
		if err != nil {
			return saved, err
		}
		if resp.StatusCode != http.StatusPartialContent ||
			resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", start, offset+length-1, size) ||
			resp.ContentLength != int64(offset+length-start) ||
			resumed && resp.Header.Get("ETag") != etag {
			resp.Body.Close()
			return saved, fmt.Errorf("range or revision not confirmed (%d)", resp.StatusCode)
		}
		if attempt == 0 {
			etag = resp.Header.Get("ETag")
		}
		if resumed {
			saved += done
		}
		pos := start - offset
		for pos < length {
			end := min(pos+page81, length)
			dest := got[pos:end]
			if pos < done {
				dest = scratch[:end-pos]
			}
			_, err = io.ReadFull(resp.Body, dest)
			if err != nil {
				break
			}
			if pos < done && !bytes.Equal(dest, got[pos:end]) {
				resp.Body.Close()
				return saved, fmt.Errorf("published content no longer matches")
			}
			pos = end
			done = max(done, pos)
		}
		resp.Body.Close()
		if err == nil && done == length {
			if sha256.Sum256(got) != want {
				return saved, fmt.Errorf("application digest mismatch")
			}
			return saved, nil
		}
		if err != io.EOF && err != io.ErrUnexpectedEOF {
			return saved, err
		}
	}
	return saved, fmt.Errorf("retry limit")
}
func run81(t *testing.T, data []byte, label string, offset, length int, cuts []int, variant string, enabled bool, wantErr bool) {
	t.Helper()
	o := &origin81{payload: data, cuts: cuts, variant: variant}
	server := httptest.NewServer(o)
	defer server.Close()
	saved, err := read81(server.Client(), server.URL+"/pack", len(data), offset, length, enabled, sha256.Sum256(data[offset:offset+length]))
	if (err != nil) != wantErr {
		t.Fatal(label, variant, enabled, err)
	}
	fmt.Printf("LR81\t%s\t%s\t%t\t%d\t%d\t%d\t%d\t%d\t%t\n", label, variant, enabled, offset, length, o.calls.Load(), o.wire.Load(), saved, err == nil)
}
func TestLR81Wire(t *testing.T) {
	type input struct {
		label string
		data  []byte
	}
	generated := make([]byte, 8<<20)
	for i := range generated {
		generated[i] = byte((i*19 + i/823) % 251)
	}
	ds := []input{{"generated", generated}}
	for _, s := range strings.Split(os.Getenv("LR81_INPUTS"), ":") {
		if s == "" {
			continue
		}
		k, p, ok := strings.Cut(s, "=")
		if !ok {
			t.Fatal(s)
		}
		d, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		ds = append(ds, input{k, d})
	}
	for _, d := range ds {
		for _, size := range []int{128 << 10, 2 << 20, 8 << 20} {
			if len(d.data) < size {
				continue
			}
			offset := min(8192, len(d.data)-size)
			for _, percent := range []int{1, 25, 50, 75, 95} {
				cut := size*percent/100 + 3
				for _, enabled := range []bool{false, true} {
					run81(t, d.data, fmt.Sprintf("%s-%d", d.label, percent), offset, size, []int{cut}, "present", enabled, false)
				}
			}
		}
	}
	for _, v := range []string{"weak", "missing", "changed", "unconfirmed", "present"} {
		fail := v == "changed" || v == "unconfirmed"
		run81(t, generated, "compat", 8192, 2<<20, []int{786432 + 3}, v, true, fail)
	}
	for _, enabled := range []bool{false, true} {
		run81(t, generated, "double", 8192, 2<<20, []int{12*page81 + 7, 24*page81 + 9}, "present", enabled, false)
	}
}
