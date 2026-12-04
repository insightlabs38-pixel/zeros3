//go:build f18

package main

// F18 read harness (research, not a regression test): opens a maintained store and reads every object of the
// F18 manifest back, current versions through the served GET path (headServed + openServedReader, as the GET handler) and retained
// history through verified manifests. Every body must equal the corpus file byte for byte and its SHA-256 the
// manifest's. Receipt: per-family read wall/CPU for current and history reads, and mismatches (must be 0).
//
//	F18_CORPUS, F18_SPLIT, F18_FAMILIES  as TestF18Ingest
//	F18_READ_STORE  store directory (read only; never removed)
//	F18_OUT, F18_LABEL  JSONL receipt file (appended) and lane label

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

func f18ReadAll(rd objectReader) ([]byte, error) {
	defer rd.close()
	var out []byte
	for {
		b, err := rd.next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
}

type f18ReadAgg struct {
	Objects            int     `json:"objects"`
	Bytes              int64   `json:"bytes"`
	WallS, CPUS        float64 `json:"-"`
	MaxWallS           float64 `json:"-"`
	Mismatch, ReadErrs int     `json:"-"`
}

func TestF18Read(t *testing.T) {
	root := os.Getenv("F18_READ_STORE")
	if root == "" {
		t.Skip("F18_READ_STORE unset")
	}
	objs := f18Manifest(t)
	var keys []string
	versions := map[string][]f18Obj{}
	for _, o := range objs {
		if versions[o.key] == nil {
			keys = append(keys, o.key)
		}
		versions[o.key] = append(versions[o.key], o)
	}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	type agg struct {
		objects, mismatch, errs int
		bytes                   int64
		wall, cpu, maxWall      float64
		med, medCPU             float64 // sum over objects of the per-object median of F18_READ_REPEAT reads
	}
	rep := 1
	if v, err := strconv.Atoi(os.Getenv("F18_READ_REPEAT")); err == nil && v > 1 {
		rep = v
	}
	// timed repeats of an already checked read: each must return the same bytes; the median wall and CPU per
	// object are added to the aggregate.
	repeat := func(a *agg, o f18Obj, first []byte, wall0, cpu0 float64, read func() ([]byte, error)) {
		walls, cpus := []float64{wall0}, []float64{cpu0}
		for r := 1; r < rep && first != nil; r++ {
			c0, w0 := f18CPU(), time.Now()
			got, err := read()
			walls, cpus = append(walls, time.Since(w0).Seconds()), append(cpus, f18CPU()-c0)
			if err != nil || !bytes.Equal(got, first) {
				a.mismatch++
				t.Errorf("%s %s: repeat read %d differs (%v)", o.key, o.name, r, err)
			}
		}
		slices.Sort(walls)
		slices.Sort(cpus)
		a.med += walls[len(walls)/2]
		a.medCPU += cpus[len(cpus)/2]
	}
	cur, hist := map[string]*agg{}, map[string]*agg{}
	get := func(m map[string]*agg, f string) *agg {
		if m[f] == nil {
			m[f] = &agg{}
		}
		return m[f]
	}
	check := func(a *agg, o f18Obj, got []byte, err error, wall, cpu float64) {
		a.objects++
		a.wall += wall
		a.cpu += cpu
		a.maxWall = max(a.maxWall, wall)
		if err != nil {
			a.errs++
			t.Errorf("%s %s: read: %v", o.key, o.name, err)
			return
		}
		want, rerr := os.ReadFile(o.file)
		sum := sha256.Sum256(got)
		if rerr != nil || !bytes.Equal(got, want) || sha256.Sum256(want) != sum {
			a.mismatch++
			t.Errorf("%s %s: body differs from the corpus file", o.key, o.name)
		}
		a.bytes += int64(len(got))
	}
	// Current versions first, each once, through the served GET path.
	for _, k := range keys {
		vs := versions[k]
		o := vs[len(vs)-1]
		read := func() ([]byte, error) {
			entry, sm, err := s.headServed("b", k)
			if err != nil {
				return nil, err
			}
			return f18ReadAll(s.openServedReader(sm, byteRange{0, entry.size - 1}))
		}
		c0, w0 := f18CPU(), time.Now()
		got, err := read()
		w, c := time.Since(w0).Seconds(), f18CPU()-c0
		check(get(cur, o.family), o, got, err, w, c)
		repeat(get(cur, o.family), o, got, w, c, read)
	}
	// Retained history in archival order: one entry per earlier version, same order as the manifest.
	for _, k := range keys {
		vs := versions[k]
		hs, _, err := s.ListVersions("b", k)
		if err != nil || len(hs) != len(vs)-1 {
			t.Errorf("%s: %d history entries for %d versions (%v)", k, len(hs), len(vs), err)
			get(hist, vs[0].family).errs++
			continue
		}
		for i, h := range hs {
			o := vs[i]
			read := func() ([]byte, error) {
				man, err := s.readVerifiedManifest(h.manifestUUID, h.manifestSHA256)
				if err != nil {
					return nil, err
				}
				return f18ReadAll(s.openObjectReader(man, byteRange{0, man.TotalLength - 1}))
			}
			c0, w0 := f18CPU(), time.Now()
			got, err := read()
			w, c := time.Since(w0).Seconds(), f18CPU()-c0
			check(get(hist, o.family), o, got, err, w, c)
			repeat(get(hist, o.family), o, got, w, c, read)
		}
	}
	for _, part := range []struct {
		name string
		m    map[string]*agg
	}{{"current", cur}, {"history", hist}} {
		for f, a := range part.m {
			f18Emit(t, map[string]any{"kind": "F18_READ", "label": os.Getenv("F18_LABEL"), "split": os.Getenv("F18_SPLIT"),
				"set": part.name, "family": f, "objects": a.objects, "bytes": a.bytes, "wall_s": a.wall, "cpu_s": a.cpu,
				"max_wall_s": a.maxWall, "mismatch": a.mismatch, "read_errors": a.errs, "repeat": rep, "wall_med_s": a.med,
				"cpu_med_s": a.medCPU})
		}
	}
}
