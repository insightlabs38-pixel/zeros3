package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"
)

type ma4246Record struct {
	Fixture string     `json:"fixture"`
	Action  string     `json:"action"`
	Pre     bool       `json:"pre_buffer"`
	Exact   bool       `json:"result_exact"`
	Source  [][2]int64 `json:"extents_open"`
	Object  int64      `json:"object_size"`
	Footer  int64      `json:"footer"`
}

func ma4246Trace(t *testing.T) map[string]ma4246Record {
	t.Helper()
	f, e := os.Open(os.Getenv("ZEROS3_MA4246_ARROW"))
	mustOK(t, e)
	defer f.Close()
	d := json.NewDecoder(f)
	out := map[string]ma4246Record{}
	count := 0
	for {
		var r ma4246Record
		e = d.Decode(&r)
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if !r.Exact {
			t.Fatal("unverified Arrow case", r.Fixture)
		}
		count++
		if r.Action != "metadata" || r.Pre {
			continue
		}
		if _, ok := out[r.Fixture]; ok {
			t.Fatal("duplicate Arrow metadata case", r.Fixture)
		}
		out[r.Fixture] = r
	}
	if count != 48 || len(out) != 8 {
		t.Fatal("incomplete Arrow source", count, len(out))
	}
	return out
}
func ma4246Paired(t *testing.T, l *repLab, file string, raw []byte, width int32, signed func(string, int, int) []byte, trace ma4246Record) {
	t.Helper()
	if trace.Object != int64(len(raw)) || trace.Footer <= 65536 || len(trace.Source) != 2 ||
		trace.Source[0] != [2]int64{trace.Object - 65536, 65536} ||
		trace.Source[1] != [2]int64{trace.Object - trace.Footer, trace.Footer - 8} {
		t.Fatal("incorrect pinned large-footer trace", trace)
	}
	for _, budget := range []int64{0, repReadCacheBytes} {
		l.s.rep.rc.Store(newRepReadCache(budget))
		before := l.s.rep.rangeReads.Load()
		var payload [2]int64
		func() {
			var step int
			repSourceObserver = func(st repReadStats, _ repCodecTrace) { payload[step] += st.StoredBytes }
			defer func() { repSourceObserver = nil }()
			for i, span := range trace.Source {
				step = i
				o, n := span[0], span[1]
				_, _, got, e := l.s.GetObjectRange("b", file, byteRange{o, o + n - 1})
				mustOK(t, e)
				if !bytes.Equal(got, raw[o:o+n]) {
					t.Fatal("native Arrow bytes differ", span)
				}
			}
		}()
		if l.s.rep.rangeReads.Load()-before != 2 {
			t.Fatal("missing typed route")
		}
		t.Logf("MA4246 pair fixture=%s layout=%d budget=%d stored1=%d stored2=%d total=%d", file, width, budget, payload[0], payload[1], payload[0]+payload[1])
	}
	// No observed calls after starting signed handlers. Cache handles are atomic.
	for _, budget := range []int64{0, repReadCacheBytes} {
		l.s.rep.rc.Store(newRepReadCache(budget))
		for _, span := range trace.Source {
			o, n := span[0], span[1]
			if !bytes.Equal(signed(file, int(o), int(n)), raw[o:o+n]) {
				t.Fatal("signed Arrow bytes differ", span)
			}
		}
	}
}
