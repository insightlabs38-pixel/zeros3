package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"
)

type ma4230ReadMeta struct {
	Fixture string     `json:"fixture"`
	Query   string     `json:"query"`
	Profile string     `json:"profile"`
	Source  [][2]int64 `json:"source"`
}

func ma4230Trace(t *testing.T, name string) map[string]ma4230ReadMeta {
	t.Helper()
	path := os.Getenv(name)
	if path == "" {
		t.Fatal("missing verified DuckDB file-interface trace", name)
	}
	f, e := os.Open(path)
	mustOK(t, e)
	defer f.Close()
	dec := json.NewDecoder(f)
	out := map[string]ma4230ReadMeta{}
	total := 0
	for {
		var r ma4230ReadMeta
		if e = dec.Decode(&r); e == io.EOF {
			break
		}
		mustOK(t, e)
		total++
		if r.Query != "metadata" || (r.Profile != "default" && r.Profile != "prefetch-off") {
			continue
		}
		key := r.Fixture + "/" + r.Profile
		if _, ok := out[key]; ok || len(r.Source) != 2 {
			t.Fatal("unexpected metadata requests", key, r.Source)
		}
		out[key] = r
	}
	if total != 36 || len(out) != 4 {
		t.Fatalf("incomplete trace %s rows=%d relevant=%d", name, total, len(out))
	}
	return out
}
func ma4230Paired(t *testing.T, l *repLab, file string, raw []byte, width int32, signed func(string, int, int) []byte, old, new map[string]ma4230ReadMeta) {
	t.Helper()
	prefetchKey, offKey := file+"/default", file+"/prefetch-off"
	if !slicesEqualReads(old[offKey].Source, new[offKey].Source) {
		t.Fatal("off profile no longer comparable", file)
	}
	for _, plan := range []struct {
		name    string
		request ma4230ReadMeta
	}{
		{"1.4.2", old[prefetchKey]}, {"2.0.1", new[prefetchKey]}, {"prefetch-off", old[offKey]},
	} {
		for _, cache := range []int64{0, repReadCacheBytes} {
			cacheObject := newRepReadCache(cache)
			l.s.rep.rc.Store(cacheObject)
			before := l.s.rep.rangeReads.Load()
			var payload [2]int64
			func() {
				var step int
				repSourceObserver = func(st repReadStats, _ repCodecTrace) { payload[step] += st.StoredBytes }
				defer func() { repSourceObserver = nil }()
				for i, span := range plan.request.Source {
					step = i
					o, n := span[0], span[1]
					if o < 0 || n <= 0 || n > int64(len(raw))-o {
						t.Fatal("trace extent outside real fixture", span)
					}
					_, _, got, e := l.s.GetObjectRange("b", file, byteRange{o, o + n - 1})
					mustOK(t, e)
					if !bytes.Equal(got, raw[o:o+n]) {
						t.Fatal("direct trace request changed", span)
					}
				}
			}()
			if l.s.rep.rangeReads.Load()-before != 2 {
				t.Fatal("trace pair was not on the native range route")
			}
			t.Logf("MA4230 pair fixture=%s layout=%d profile=%s parsed_budget=%d stored1=%d stored2=%d stored_total=%d",
				file, width, plan.name, cache, payload[0], payload[1], payload[0]+payload[1])
		}
	}
	// Every measured native range is complete and the global, test-only
	// observer is nil before a server handler is allowed to run. Reading
	// the body to EOF does not wait for streamObject's deferred close.
	for _, plan := range [][][2]int64{old[prefetchKey].Source, new[prefetchKey].Source, old[offKey].Source} {
		for _, budget := range []int64{0, repReadCacheBytes} {
			l.s.rep.rc.Store(newRepReadCache(budget))
			for _, span := range plan {
				o, n := span[0], span[1]
				if !bytes.Equal(signed(file, int(o), int(n)), raw[o:o+n]) {
					t.Fatal("signed trace request changed", span)
				}
			}
		}
	}

}
func slicesEqualReads(a, b [][2]int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
