package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type file2068 struct{ File, Path, Blob, SHA256 string }

func cpu2068() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogFirstWitnessCost2083(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	paths, e := filepath.Glob("/tmp/zs-resume/studies/2042/data/*/manifest.json")
	must(e)
	sort.Strings(paths)
	var fs []file2068
	for _, path := range paths {
		b, e := os.ReadFile(path)
		must(e)
		var m struct{ Parent, Target struct{ Files []file2068 } }
		must(json.Unmarshal(b, &m))
		fs = append(fs, m.Parent.Files...)
		fs = append(fs, m.Target.Files...)
	}
	if len(fs) != 1070 {
		t.Fatal("actual pinned original file inventory", len(fs))
	}
	for _, count := range []int{512, 1070} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			rootDir := t.TempDir()
			s, e := OpenStore(rootDir)
			must(e)
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			must(s.CreateBucket("actual"))
			metas := map[[32]byte][]byte{}
			var order [][32]byte
			for i, f := range fs[:count] {
				body, e := os.ReadFile(f.File)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(body)) != f.SHA256 {
					t.Fatal("actual original file")
				}
				o, e := s.PutObject("actual", fmt.Sprintf("source-%04d", i), body, "application/octet-stream", nil)
				must(e)
				m, _, e := s.loadManifestBytesV(o.manifestUUID, o.manifestSHA256, nil)
				must(e)
				if sha256.Sum256(m) != o.manifestSHA256 {
					t.Fatal("actual native metadata")
				}
				if _, ok := metas[o.manifestSHA256]; !ok {
					order = append(order, o.manifestSHA256)
					metas[o.manifestSHA256] = bytes.Clone(m)
				}
			}
			// Native ordinary PutObject may already pack metadata hot.
			// Move actual sealed source packs to cold first, as in 2061;
			// only add exact cold copies for metadata not yet located.
			s.sealSegments()
			must(s.Close())
			s = nil
			_, e = tierMove(rootDir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			must(e)
			s, e = OpenStore(rootDir)
			must(e)
			var absent [][32]byte
			for _, id := range order {
				if _, ok := s.packSnap().lookup(id); !ok {
					absent = append(absent, id)
				}
			}
			for start := 0; start < len(absent); start += 64 {
				end := min(start+64, len(absent))
				p, e := s.newPackBuilder(tierCold, nil, end-start)
				must(e)
				for _, id := range absent[start:end] {
					p.Add(id, metas[id])
				}
				path, entries, e := p.Finish()
				must(e)
				_, e = s.publishPack(tierCold, path, entries)
				must(e)
			}
			st := s.packSnap()
			cold := 0
			for _, id := range order {
				loc, ok := st.lookup(id)
				if ok && loc.tier == tierCold {
					cold++
				}
			}
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal("actual native live scan")
			}
			live := rr.liveSet()
			stock := packUsagesForState(st, live)
			var observedCalls int
			witnesses := func() ([]packUsage, map[string][32]byte) {
				observedCalls = 0
				m := map[string][32]byte{}
				got := packUsagesForStateObserved(st, live, func(p packInfo, id [32]byte) {
					if p.tier == tierCold {
						observedCalls++
						if _, ok := m[p.id]; !ok {
							m[p.id] = id
						}
					}
				})
				return got, m
			}
			got, w := witnesses()
			if !reflect.DeepEqual(stock, got) {
				t.Fatal("exact pack totals")
			}
			var kept, metadata int
			chosen := ""
			for _, u := range stock {
				if u.tier == tierCold && u.LiveManifestRecords > 0 {
					kept++
					metadata += u.LiveManifestRecords
					if _, ok := w[u.ID]; !ok {
						t.Fatal("missing witness")
					}
					if u.LiveManifestRecords >= 2 {
						chosen = u.ID
					}
				}
			}
			if observedCalls != kept {
				t.Fatal("observer called more than once per actual kept pack", observedCalls, kept)
			}
			t.Logf("actual first-only callbacks roots=%d live=%d callbacks=%d", count, metadata, observedCalls)
			if cold == 0 || kept != len(w) || metadata != cold || chosen == "" {
				t.Fatal("actual witness geometry", kept, len(w), metadata, cold)
			}
			t.Logf("actual roots=%d unique-cold-metadata=%d kept-packs=%d", count, cold, kept)
			for pair := 0; pair < 12; pair++ {
				for k := 0; k < 2; k++ {
					arm := (pair + k) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, now := cpu2068(), time.Now()
					for j := 0; j < 128; j++ {
						if arm == 0 {
							if v := packUsagesForState(st, live); len(v) != len(stock) {
								t.Fatal("stock count")
							}
						} else {
							v, m := witnesses()
							if len(v) != len(stock) || len(m) != len(w) {
								t.Fatal("observed count")
							}
						}
					}
					runtime.ReadMemStats(&b)
					t.Logf("actual roots=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d", count, pair, arm, cpu2068()-cpu, time.Since(now).Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			s.offloadKeptWitness = w
			id := w[chosen]
			if !s.offloadHintStillPlaced(st, chosen) {
				t.Fatal("stable cold witness")
			}
			p, e := s.newPackBuilder(tierHot, nil, 1)
			must(e)
			p.Add(id, metas[id])
			path, entries, e := p.Finish()
			must(e)
			_, e = s.publishPack(tierHot, path, entries)
			must(e)
			st = s.packSnap()
			if s.offloadHintStillPlaced(st, chosen) {
				t.Fatal("old witness still kept")
			}
			got, newW := witnesses()
			if newW[chosen] == id || newW[chosen] == ([32]byte{}) {
				t.Fatal("fresh alternate witness missing")
			}
			left := 0
			for _, u := range got {
				if u.ID == chosen {
					left = u.LiveManifestRecords
				}
			}
			if left == 0 {
				t.Fatal("fresh metadata keep lost")
			}
			s.offloadKeptWitness = newW
			if !s.offloadHintStillPlaced(st, chosen) {
				t.Fatal("alternate native witness not kept")
			}
			for _, i := range []int{0, count / 2, count - 1} {
				_, body, e := s.GetObject("actual", fmt.Sprintf("source-%04d", i))
				must(e)
				want, e := os.ReadFile(fs[i].File)
				must(e)
				if !bytes.Equal(body, want) {
					t.Fatal("actual native original body")
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual roots=%d old-witness-moved=true remaining-metadata=%d alternate-kept=true", count, left)
		})
	}
}
