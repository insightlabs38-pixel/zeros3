package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Test-only local reuse reference: destination job was derived from a verified
// medium. Compare all same-set parameters and exact table bytes before copy.
func referenceRecallReuse3301(dst, src string) (int64, error) {
	var job RecallJob
	raw, err := os.ReadFile(filepath.Join(dst, recallFile))
	if err != nil {
		return 0, err
	}
	if err = json.Unmarshal(raw, &job); err != nil {
		return 0, err
	}
	a, err := openRecallSet(dst)
	if err != nil {
		return 0, err
	}
	defer a.Close()
	b, err := openRecallSet(src)
	if err != nil {
		return 0, err
	}
	defer b.Close()
	if a.info.Set != job.Set || a.info.Set != b.info.Set || a.info.Archive != b.info.Archive || a.info.BootstrapSHA != b.info.BootstrapSHA || a.g != b.g {
		return 0, fmt.Errorf("not same verified archive geometry")
	}
	ra, err := os.ReadFile(filepath.Join(dst, "slices.bin"))
	if err != nil {
		return 0, err
	}
	rb, err := os.ReadFile(filepath.Join(src, "slices.bin"))
	if err != nil {
		return 0, err
	}
	var l int
	for j := range a.sums {
		l += len(a.sums[j]) * 32
		if !slices.Equal(a.sums[j], b.sums[j]) {
			return 0, fmt.Errorf("different digest tables")
		}
	}
	if len(ra) != l || len(rb) != l || !slices.Equal(ra, rb) {
		return 0, fmt.Errorf("bad digest tables")
	}
	if len(job.Need) != len(a.sums) {
		return 0, fmt.Errorf("bad plan dimensions")
	}
	var copied int64
	for j, need := range job.Need {
		done, err := readRecallDone(dst, j, a.g.slices(j))
		if err != nil {
			return copied, err
		}
		var todo []int
		for _, s := range need {
			if s < 0 || s >= len(done) {
				return copied, fmt.Errorf("bad slice in plan")
			}
			if done[s] {
				continue
			}
			if v := b.slice(j, s); v != nil && sha256.Sum256(v) == a.sums[j][s] {
				todo = append(todo, s)
			}
		}
		if len(todo) == 0 {
			continue
		}
		// A local job may have a physical sparse file without a durable mark.
		// Only the already verified marked slices enter the existing durable stage path.
		n, err := stageColumn(dst, a.g, j, todo, b.src[j], a.sums[j])
		for _, s := range todo[:n] {
			lo, hi := a.g.span(j, s)
			copied += hi - lo
		}
		if err != nil {
			return copied, err
		}
	}
	return copied, nil
}
func TestBacklogRecallSameSetReuse3301(t *testing.T) {
	x := makeRecallFixture3293(t)
	geo := mediaGeometries["none"]
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	stage := func(p string, roots []archiveRoot, media []string) RecallStatus {
		t.Helper()
		st, e := runRecall(p, roots, nil, nil, media, geo, false)
		must(e)
		return st
	}
	root := []archiveRoot{x.root}
	dir := filepath.Dir(x.job)
	full := filepath.Join(dir, "source-full")
	partial := filepath.Join(dir, "source-partial")
	baseline := filepath.Join(dir, "destination-baseline")
	empty := filepath.Join(dir, "source-no-overlap")
	if q := stage(empty, root, x.media[4:5]); q.Status != "waiting" || q.Staged != 0 {
		t.Fatal(q)
	}
	a := stage(full, root, x.media)
	if a.Status != "complete" {
		t.Fatal(a)
	}
	must(checkRecallRoot3293(t, x, full))
	p := stage(partial, root, x.media[:1])
	if p.Status != "waiting" || p.Staged == 0 {
		t.Fatal(p)
	}
	b := stage(baseline, root, x.media[4:5])
	if b.Status != "waiting" {
		t.Fatal(b)
	}
	b = stage(baseline, nil, x.media)
	if b.Status != "complete" {
		t.Fatal(b)
	}
	must(checkRecallRoot3293(t, x, baseline))
	var baselineBytes int64
	for _, m := range b.Media {
		baselineBytes += m.NewBytes
	}
	for _, tc := range []struct {
		name, source string
		complete     bool
	}{{"complete", full, true}, {"partial", partial, false}, {"none", empty, false}} {
		t.Run(tc.name, func(t *testing.T) {
			dst := filepath.Join(dir, "dest-"+tc.name)
			stage(dst, root, x.media[4:5])
			sourceDigest := func() [32]byte {
				h := sha256.New()
				must(filepath.WalkDir(tc.source, func(path string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() {
						return nil
					}
					r, e := os.ReadFile(path)
					if e != nil {
						return e
					}
					fmt.Fprintf(h, "%s:%x\n", filepath.Base(path), sha256.Sum256(r))
					return nil
				}))
				var out [32]byte
				copy(out[:], h.Sum(nil))
				return out
			}
			raw0 := sourceDigest()
			n, e := referenceRecallReuse3301(dst, tc.source)
			must(e)
			if (n <= 0) != (tc.name == "none") || n > baselineBytes {
				t.Fatal("copy bytes", n, baselineBytes)
			}
			q := stage(dst, nil, nil)
			if (q.Status == "complete") != tc.complete {
				t.Fatal(q)
			}
			again, e := referenceRecallReuse3301(dst, tc.source)
			must(e)
			if again != 0 {
				t.Fatal("duplicate staging", again)
			}
			q = stage(dst, nil, x.media)
			if q.Status != "complete" {
				t.Fatal(q)
			}
			must(checkRecallRoot3293(t, x, dst))
			var mediumBytes int64
			for _, m := range q.Media {
				mediumBytes += m.NewBytes
			}
			if n+mediumBytes != baselineBytes {
				t.Fatal(n, mediumBytes, baselineBytes)
			}
			raw1 := sourceDigest()
			if raw0 != raw1 {
				t.Fatal("source plan changed")
			}
			t.Logf("actual archive source=%d bytes baseline physical staging=%d reused local=%d remaining media=%d", len(x.data), baselineBytes, n, mediumBytes)
		})
	}
}
