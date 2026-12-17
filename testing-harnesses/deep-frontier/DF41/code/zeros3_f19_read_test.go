//go:build f19

package main

// F19 read-back exactness: every current version (served GET path) and every retained history version of every
// key the trace touched is read in full and hashed; the hash must equal the manifest's content SHA-256 and the
// state the trace implies (simulated: every PUT and DELETE archives the current version, prune keeps the newest
// two history versions). Receipt per family and set: objects, bytes, wall, CPU, mismatches.
//
//	F19_TRACE F19_READ_STORE F19_OUT F19_LABEL

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

func f19ReadAll(rd objectReader) ([]byte, error) {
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

func TestF19Read(t *testing.T) {
	root := os.Getenv("F19_READ_STORE")
	if root == "" {
		t.Skip("F19_READ_STORE unset")
	}
	ops := f19Trace(t)
	cur, hist, fam := map[string]string{}, map[string][]string{}, map[string]string{}
	var keys []string
	for _, o := range ops {
		if _, ok := fam[o.key]; !ok {
			keys = append(keys, o.key)
			fam[o.key] = o.fam
		}
		switch o.op {
		case "put":
			if c, ok := cur[o.key]; ok {
				hist[o.key] = append(hist[o.key], c)
			}
			cur[o.key] = o.sha
		case "delete":
			if c, ok := cur[o.key]; ok {
				hist[o.key] = append(hist[o.key], c)
				delete(cur, o.key)
			}
		case "prune":
			if h := hist[o.key]; len(h) > 2 {
				hist[o.key] = h[len(h)-2:]
			}
		}
	}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	out, err := os.OpenFile(os.Getenv("F19_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	rec := f19Rec{out}
	type agg struct {
		objects, mismatch, errs, stateErr int
		bytes                             int64
		wall, cpu, maxWall                float64
	}
	aggs := map[string]*agg{}
	get := func(set, f string) *agg {
		k := set + "\t" + f
		if aggs[k] == nil {
			aggs[k] = &agg{}
		}
		return aggs[k]
	}
	check := func(a *agg, what string, got []byte, err error, manSHA string, w, c float64) string {
		a.objects++
		a.wall, a.cpu, a.maxWall = a.wall+w, a.cpu+c, max(a.maxWall, w)
		if err != nil {
			a.errs++
			t.Errorf("%s: %v", what, err)
			return ""
		}
		sum := sha256.Sum256(got)
		h := hex.EncodeToString(sum[:])
		if manSHA != "" && h != manSHA {
			a.mismatch++
			t.Errorf("%s: read %s, manifest says %s", what, h, manSHA)
		}
		a.bytes += int64(len(got))
		return h
	}
	for _, k := range keys {
		f := fam[k]
		want, live := cur[k]
		entry, sm, err := s.headServed("b", k)
		if !live {
			if err == nil && entry != nil {
				get("current", f).stateErr++
				t.Errorf("%s: deleted key still served", k)
			}
		} else {
			c0, w0 := f19CPU(), time.Now()
			var got []byte
			if err == nil {
				got, err = f19ReadAll(s.openServedReader(sm, byteRange{0, entry.size - 1}))
			}
			h := check(get("current", f), k, got, err, "", time.Since(w0).Seconds(), f19CPU()-c0)
			if h != want {
				get("current", f).stateErr++
				t.Errorf("%s: current %s, trace says %s", k, h, want)
			}
		}
		hs, _, err := s.ListVersions("b", k)
		if err != nil {
			get("history", f).errs++
			t.Errorf("%s: versions: %v", k, err)
			continue
		}
		var seen []string
		for _, hv := range hs {
			c0, w0 := f19CPU(), time.Now()
			man, err := s.readVerifiedManifest(hv.manifestUUID, hv.manifestSHA256)
			var got []byte
			manSHA := ""
			if err == nil {
				manSHA = man.ObjectSHA256
				got, err = f19ReadAll(s.openObjectReader(man, byteRange{0, man.TotalLength - 1}))
			}
			seen = append(seen, check(get("history", f), k+" history", got, err, manSHA, time.Since(w0).Seconds(), f19CPU()-c0))
		}
		exp := slices.Clone(hist[k])
		slices.Sort(exp)
		slices.Sort(seen)
		if !slices.Equal(exp, seen) {
			get("history", f).stateErr++
			t.Errorf("%s: history %d versions, trace implies %d (or contents differ)", k, len(seen), len(exp))
		}
	}
	for k, a := range aggs {
		set, f, _ := cutTab(k)
		rec.emit(map[string]any{"kind": "F19_READ", "label": os.Getenv("F19_LABEL"), "set": set, "fam": f, "objects": a.objects,
			"bytes": a.bytes, "wall_s": a.wall, "cpu_s": a.cpu, "max_wall_s": a.maxWall, "mismatch": a.mismatch,
			"read_errors": a.errs, "state_errors": a.stateErr})
	}
}

func cutTab(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '\t' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}
