package main

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestDF238Server runs, shows and checks a derivation through /_zeros3/v1/derive, as `zeros3 derive -endpoint` does: the answers are
// those of the store, a conflict is a 409 DeriveConflict and publishes nothing, and the discovery names the operation.
func TestDF238Server(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("rel"))
	cs := df145Serve(t, s)
	rng := rand.New(rand.NewPCG(238, 9))
	when := time.Unix(1_700_000_000, 0).UTC()
	x := &df238Set{s: s, objs: map[string][]byte{}}
	x.put(t, "a-1.tar", df238Tar(df238Files{{"a/", ""}, {"a/one", df238Bytes(rng, 40<<10)}, {"a/two", "two"}}, when))
	x.put(t, "b-1.whl", df238Zip(df238Files{{"b/m.py", df238Bytes(rng, 9000)}, {"b/n.py", df238Bytes(rng, 300)}}, when))
	x.put(t, "notes.txt", []byte("notes"))

	if d, err := discoverZeroS3(cs); err != nil || d.Derive != deriveAPI {
		t.Fatalf("discovery: %+v %v", d, err)
	}
	req := &DeriveRequest{Version: 1, New: true, Recipe: df238Recipe(), Operation: newUUIDv7(), Name: "rel"}
	res := &DeriveResult{}
	mustOK(t, deriveCall(cs, http.MethodPost, url.Values{}, req, res))
	if !res.Complete || res.Work.Made != 3 || res.Work.Units != 3 {
		t.Fatalf("run: %+v", res)
	}
	df238Check(t, x, res)
	again := &DeriveResult{}
	mustOK(t, deriveCall(cs, http.MethodPost, url.Values{}, req, again))
	if !again.Present || again.Series != res.Series || again.Generation != res.Generation || again.Commitment != res.Commitment {
		t.Fatalf("the same request again: present %v series %s gen %d, first %s %d", again.Present, again.Series, again.Generation, res.Series, res.Generation)
	}

	other := *req
	other.Operation = newUUIDv7()
	other.Series = res.Series
	if err := deriveCall(cs, http.MethodPost, url.Values{}, &other, &DeriveResult{}); err == nil || !strings.Contains(err.Error(), "exists") {
		t.Fatalf("a new derivation of an existing series: %v", err)
	}
	x.put(t, "a-2.tar", df238Tar(df238Files{{"a/", ""}, {"a/one", df238Bytes(rng, 40<<10)}}, when))
	next := &DeriveResult{}
	mustOK(t, deriveCall(cs, http.MethodPost, url.Values{}, &DeriveRequest{Version: 1, Series: res.Series, Operation: newUUIDv7()}, next))
	if next.Generation != res.Generation+1 || next.Work.Kept != 3 || next.Work.Made != 1 {
		t.Fatalf("next: %+v", next.Work)
	}
	df238Check(t, x, next)

	shown := &DeriveResult{}
	mustOK(t, deriveCall(cs, http.MethodGet, url.Values{"series": {res.Series}, "generation": {"0"}}, nil, shown))
	local, err := s.DeriveAt(res.Series, 0)
	mustOK(t, err)
	if shown.Generation != next.Generation || shown.Output != local.Output || shown.RecipeID != local.RecipeID || shown.InputsID != local.InputsID || shown.UnitsSHA != local.UnitsSHA {
		t.Fatalf("show: %+v, the store says %+v", shown, local)
	}
	v := &DeriveVerified{}
	mustOK(t, deriveCall(cs, http.MethodGet, url.Values{"series": {res.Series}, "generation": {"1"}, "verify": {"1"}}, nil, v))
	if !v.OK || v.Generation != 1 || v.Entries == 0 {
		t.Fatalf("verify: %+v", v)
	}

	trees, _ := s.FileTrees()
	r := df238Recipe()
	r.Steps = append(r.Steps, DeriveStep{Input: "rel", Op: "copy", Include: []string{"a-1.tar"}, To: "out/a-1"})
	err = deriveCall(cs, http.MethodPost, url.Values{}, &DeriveRequest{Version: 1, New: true, Recipe: r, Operation: newUUIDv7()}, &DeriveResult{})
	if err == nil || !strings.Contains(err.Error(), "DeriveConflict") {
		t.Fatalf("a conflict: %v", err)
	}
	if after, _ := s.FileTrees(); len(after) != len(trees) {
		t.Fatalf("a refused run left trees: %v %v", trees, after)
	}
	err = deriveCall(cs, http.MethodGet, url.Values{"series": {newUUIDv7()}}, nil, &DeriveResult{})
	if err == nil {
		t.Fatal("an unknown series was shown")
	}
	err = deriveCall(cs, http.MethodPost, url.Values{}, &DeriveRequest{Version: 1, New: true, Recipe: &DeriveRecipe{Version: 1, Inputs: r.Inputs, Steps: []DeriveStep{{Input: "rel", Op: "exec"}}}, Operation: newUUIDv7()}, &DeriveResult{})
	if err == nil || !strings.Contains(err.Error(), "exec") {
		t.Fatalf("an unknown operator: %v", err)
	}
}

// TestDF238Concurrent runs two refreshes of one series at the same time, beside retention of the output tree and a prune of the
// series: a run publishes or finds a writer open and is refused (then it goes through alone), every published generation verifies, and nothing a record names is gone.
func TestDF238Concurrent(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("rel"))
	rng := rand.New(rand.NewPCG(238, 10))
	when := time.Unix(1_700_000_000, 0).UTC()
	x := &df238Set{s: s, objs: map[string][]byte{}}
	for i := range 4 {
		x.put(t, "p-"+string(rune('a'+i))+".tar.gz", df238Gzip(df238Tar(df238Files{{"p/", ""}, {"p/f", df238Bytes(rng, 30<<10)}, {"p/g", df238Bytes(rng, 500)}}, when)))
	}
	x.put(t, "notes.txt", []byte("notes"))
	first := df238Run(t, s, "", df238Recipe(), 0)
	for round := range 3 {
		x.put(t, "q-"+string(rune('a'+round))+".tar", df238Tar(df238Files{{"q/h", df238Bytes(rng, 20<<10)}}, when))
		var wg sync.WaitGroup
		errs := make([]error, 4)
		for i := range 2 {
			wg.Go(func() {
				_, errs[i] = s.Derive(context.Background(), &DeriveRequest{Version: 1, Series: first.Series, Operation: newUUIDv7(), Keep: 2})
			})
		}
		wg.Go(func() { _, errs[2] = s.FileTreeRetain(first.Output.Tree, 1) })
		wg.Go(func() { _, errs[3] = s.CapturePrune(first.Series, 2) })
		wg.Wait()
		ok := 0
		for i, err := range errs {
			switch {
			case err == nil:
				if i < 2 {
					ok++
				}
			case errors.Is(err, errVolumeBusy) || i < 2 && errors.Is(err, errVolumeConflict): // one writer of the output at a time
			default:
				t.Fatalf("round %d, call %d: %v", round, i, err)
			}
		}
		if ok == 0 { // both found a writer open (the prune's or the other's): alone, a run goes through
			df238Run(t, s, first.Series, nil, 2)
		}
		if _, err := s.CapturePrune(first.Series, 2); err != nil { // alone, it is not busy
			t.Fatalf("round %d: prune: %v", round, err)
		}
		last, err := s.DeriveAt(first.Series, 0)
		mustOK(t, err)
		df238Check(t, x, last)
		h, err := s.CaptureHistory(first.Series)
		mustOK(t, err)
		for _, c := range h.Generations {
			v, err := s.DeriveVerify(first.Series, c.Generation)
			mustOK(t, err)
			if !v.OK {
				t.Fatalf("round %d, record %d: %+v", round, c.Generation, v)
			}
		}
	}
}

// FuzzDF238Decode gives arbitrary bytes to the decoder as an input of a check: it refuses or describes, and never panics or names a
// path outside the unit.
func FuzzDF238Decode(f *testing.F) {
	when := time.Unix(1_700_000_000, 0).UTC()
	files := df238Files{{"d/", ""}, {"d/a", "alpha"}, {"d/l", "->a"}, {"d/h", "=>d/a"}}
	f.Add(df238Tar(files, when))
	f.Add(df238Gzip(df238Tar(files, when)))
	f.Add(df238Zip(df238Files{{"z/", ""}, {"z/a", "alpha"}, {"z/b", strings.Repeat("b", 400)}}, when))
	f.Add(df238Gzip([]byte("just text")))
	var bad bytes.Buffer
	tw := tar.NewWriter(&bad)
	tw.WriteHeader(&tar.Header{Name: "../x", Typeflag: tar.TypeReg, Size: 1})
	tw.Write([]byte("x"))
	tw.Close()
	f.Add(bad.Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		in := &composeInput{size: int64(len(b)), open: func(off, n int64) io.ReadCloser {
			return io.NopCloser(bytes.NewReader(b[off : off+n]))
		}}
		for _, strip := range []int{0, 1} {
			e := &deriveExpect{u: &deriveUnit{Target: "t/u"}, strip: strip, want: map[string]*deriveEntry{}, explicit: map[string]bool{}}
			err := deriveDecode(in, "in/x.tar", e)
			if err != nil {
				continue
			}
			for p := range e.want {
				if p != "t/u" && !strings.HasPrefix(p, "t/u/") {
					t.Fatalf("strip %d: %q is outside the unit", strip, p)
				}
			}
		}
	})
}
