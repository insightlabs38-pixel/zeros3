package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

var ma646Families = []struct{ name, older, newer string }{
	{"curl", "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz"},
	{"nginx", "nginx-1.26.2.tar.gz", "nginx-1.26.3.tar.gz"},
	{"jq", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"},
}

func TestMA646BuildSharedSeeds(t *testing.T) {
	root, archive := os.Getenv("MA646_SEEDS"), os.Getenv("LR304_CORPUS")
	if root == "" || archive == "" || os.Getenv("MA646_CREATE") != "1" {
		t.Skip("explicit seed build only")
	}
	useProductionLayout(t)
	for _, f := range ma646Families {
		hot, mixed := filepath.Join(root, f.name, "hot"), filepath.Join(root, f.name, "mixed")
		mustOK(t, os.MkdirAll(filepath.Dir(hot), 0700))
		s, e := OpenStore(hot)
		mustOK(t, e)
		mustOK(t, s.CreateBucket("source"))
		prior, _ := lr304OneArchive(t, s, filepath.Join(archive, f.older), nil)
		tierPublishSnapshot(t, s, "source")
		now, _ := lr304OneArchive(t, s, filepath.Join(archive, f.newer), prior)
		// Large exact archival bodies in the same real fixture create the
		// ordinary direct packs whose offload decision is not metadata-only.
		for i, name := range []string{"side-archive-old", "side-archive-new"} {
			file := f.older
			if i == 1 {
				file = f.newer
			}
			b, e := os.ReadFile(filepath.Join(archive, file))
			mustOK(t, e)
			mustPutObject(t, s, "source", name, b, "application/octet-stream", nil)
		}
		s.sealSegments()
		mustOK(t, s.Close())
		mustOK(t, RemoteInit(hot, remoteConfig{Endpoint: "http://127.0.0.1:9", Bucket: "scratch", Region: "us-east-1"}))
		mustOK(t, os.CopyFS(mixed, os.DirFS(hot)))
		_, e = tierMove(mixed, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
		mustOK(t, e)
		sm, e := OpenStore(mixed)
		mustOK(t, e)
		mustPutObject(t, sm, "source", "owned-audit-probe-hot", genRandomBytes(646, 1310720), "application/octet-stream", nil)
		sm.sealSegments()
		mustOK(t, sm.Close())
		t.Logf("MA646 seed %s old=%d current=%d", f.name, len(prior), len(now))
	}
}
func TestMA646DryOwnership(t *testing.T) {
	root := os.Getenv("MA646_SEEDS")
	if root == "" {
		t.Skip("shared exact seed only")
	}
	useProductionLayout(t)
	rows := slices.Clone(ma646Families)
	if os.Getenv("MA646_REVERSE") == "1" {
		slices.Reverse(rows)
	}
	for _, f := range rows {
		for _, shape := range []string{"hot", "mixed"} {
			t.Run(f.name+"/"+shape, func(t *testing.T) {
				dir := filepath.Join(root, f.name, shape)
				s, e := OpenStore(dir)
				mustOK(t, e)
				defer s.Close()
				var cohort string
				recordCohorts646 = func(groups [][]offloadMember) {
					h := sha256.New()
					for _, g := range groups {
						fmt.Fprintf(h, "group:%d\n", len(g))
						for _, m := range g {
							io.WriteString(h, m.info.id+" "+m.cohort+"\n")
						}
					}
					cohort = hex.EncodeToString(h.Sum(nil))
				}
				o := DefaultRemoteOffloadOptions()
				r, e := s.remoteOffload(o)
				mustOK(t, e)
				recordCohorts646 = nil
				if !r.DryRun || shape == "hot" && r.Packs != 0 || shape == "mixed" && r.Packs == 0 {
					t.Fatalf("unexpected dry control: %+v", r)
				}
				serialized, e := json.Marshal(r)
				mustOK(t, e)
				report := sha256.Sum256(serialized)
				const n = 6
				var ns, mem, objs []int64
				for range 5 {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for range n {
						x, e := s.remoteOffload(o)
						mustOK(t, e)
						if x != r {
							t.Fatal("timed dry report changed")
						}
					}
					ns = append(ns, time.Since(start).Nanoseconds()/n)
					runtime.ReadMemStats(&b)
					mem = append(mem, int64(b.TotalAlloc-a.TotalAlloc)/n)
					objs = append(objs, int64(b.Mallocs-a.Mallocs)/n)
				}
				slices.Sort(ns)
				slices.Sort(mem)
				slices.Sort(objs)
				t.Logf("MA646 family=%s shape=%s packs=%d cohort=%s report=%x ns=%v bytes=%v objects=%v exact=true", f.name, shape, r.Packs, cohort, report, ns, mem, objs)
			})
		}
	}
}
