package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

func canonicalOwners1021Holdout(v []repOwner) []repOwner {
	sort.Slice(v, func(i, j int) bool { return bytes.Compare(v[i].Section[:], v[j].Section[:]) < 0 })
	return v
}
func TestBacklogCatalogKeys1021Holdout(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1021_ROOT"), "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	n := 4096
	if os.Getenv("ZEROS3_1021_SMALL") != "" {
		n = 1024
	}
	keys := make([]uint64, n)
	for i := range keys {
		sum := sha256.Sum256(binary.LittleEndian.AppendUint64([]byte("catalog heldout alternate hash"), uint64(i)))
		keys[i] = binary.LittleEndian.Uint64(sum[:8])
	}
	versions := map[uint64]int{}
	for r := 0; r < 8; r++ {
		for j := 0; j < 32; j++ {
			versions[keys[(r*239+j*113)%n]]++
		}
		src := actualMerkle1021Holdout(raw, keys, versions)
		if _, e = s.PutObject("b", fmt.Sprintf("rev-%d", r), src, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	// Three unrelated revisions exercise additional unique catalog sections.
	for r := 0; r < 3; r++ {
		v := map[uint64]int{}
		for _, k := range keys {
			v[k] = 100 + r*317
		}
		src := actualMerkle1021Holdout(raw, keys, v)
		if _, e = s.PutObject("b", fmt.Sprintf("other-%d", r), src, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	for phase := 0; phase < 2; phase++ {
		if phase == 1 {
			for j := 0; j < 3; j++ {
				k := fmt.Sprintf("rev-%d", j)
				if e = s.DeleteObject("b", k); e != nil {
					t.Fatal(e)
				}
				zero := 0
				pl, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pl); e != nil {
					t.Fatal(e)
				}
			}
			s.sealSegments()
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
		}
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("deep", e, vr.Issues)
		}
		s.repEnsure()
		s.rep.catMu.RLock()
		ids := make([][32]byte, 0, len(s.rep.cat.roots))
		for id := range s.rep.cat.roots {
			ids = append(ids, id)
		}
		s.rep.catMu.RUnlock()
		sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
		if len(ids) < 4 {
			t.Fatal("missing actual representation roots", len(ids))
		}
		for trial := 0; trial < 4; trial++ {
			var refs [2]*storeRepSource
			for i := range refs {
				refs[i] = s.newRepSource(nil, s.repDescLookup)
			}
			var old *repCatalogStock1021
			var next *repCatalog
			var ns [2]int64
			var alloc [2]uint64
			for j := 0; j < 2; j++ {
				arm := (trial + j) % 2
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				if arm == 0 {
					old, e = rebuildRepCatalogStock1021(refs[0], ids)
				} else {
					next, e = rebuildRepCatalog(refs[1], ids)
				}
				if e != nil {
					t.Fatal(e)
				}
				ns[arm] = time.Since(at).Nanoseconds()
				runtime.ReadMemStats(&b)
				alloc[arm] = b.TotalAlloc - a.TotalAlloc
			}
			compare := func() {
				if !reflect.DeepEqual(old.mappings(), next.mappings()) || old.records() != next.records() || old.nSections() != next.nSections() {
					t.Fatal("exact catalog mappings")
				}
				for key := range old.idx {
					dom, k, ok := strings.Cut(key, "\x00")
					if !ok {
						t.Fatal("key")
					}
					a, b := canonicalOwners1021Holdout(old.owners(dom, []byte(k))), canonicalOwners1021Holdout(next.owners(dom, []byte(k)))
					if !reflect.DeepEqual(a, b) {
						t.Fatal("exact owners")
					}
					for _, o := range a {
						if old.inSection(dom, []byte(k), o.Section) != next.inSection(dom, []byte(k), o.Section) {
							t.Fatal("section presence")
						}
					}
					ar, ao, ae := old.resolve(dom, []byte(k))
					br, bo, be := next.resolve(dom, []byte(k))
					if ar != br || ao != bo || fmt.Sprint(ae) != fmt.Sprint(be) {
						t.Fatal("resolve")
					}
				}
			}
			compare()
			var keysOld, keysNext int64
			shared := 0
			for _, sec := range old.secs {
				keysOld += int64(cap(sec.keys) * 24)
				for _, k := range sec.keys {
					keysOld += int64(cap(k))
				}
			}
			for _, sec := range next.secs {
				keysNext += int64(cap(sec.keys) * 16)
				for _, k := range sec.keys {
					keysNext += int64(len(k))
				}
				if len(sec.reps) > 1 {
					shared++
				}
			}
			if shared == 0 {
				t.Fatal("no actual shared section")
			}
			nrec := next.records()
			at := time.Now()
			for _, id := range ids[:len(ids)/2] {
				old.remove(id)
			}
			oldRemove := time.Since(at)
			at = time.Now()
			for _, id := range ids[:len(ids)/2] {
				next.remove(id)
			}
			newRemove := time.Since(at)
			compare()
			for _, id := range slices.Backward(ids[:len(ids)/2]) {
				if e = old.ingest(id); e != nil {
					t.Fatal(e)
				}
				if e = next.ingest(id); e != nil {
					t.Fatal(e)
				}
			}
			compare()
			t.Logf("catkeys1021 phase=%d trial=%d roots=%d records=%d sections=%d shared=%d old_alloc=%d new_alloc=%d old_ns=%d new_ns=%d old_remove_ns=%d new_remove_ns=%d old_section_keys_charge=%d new_section_keys_upper=%d", phase, trial, len(ids), nrec, next.nSections(), shared, alloc[0], alloc[1], ns[0], ns[1], oldRemove.Nanoseconds(), newRemove.Nanoseconds(), keysOld, keysNext)
			refs[0].close()
			refs[1].close()
		}
	}
}
