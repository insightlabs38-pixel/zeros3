package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func recoveredOldBuckets3299(s *Store) ([]RecoveryBucket, []RecoveryRoot, error) {
	var settings []RecoveryBucket
	var roots []RecoveryRoot
	for _, b := range s.ListBuckets() {
		rb := RecoveryBucket{Name: b.name, Created: b.createdAt.UTC(), Versioning: s.keepsVersions(b.name), Follows: s.followOf(b.name) != nil}
		if l, e := s.lifecycleOf(b.name); e == nil {
			rb.Lifecycle = l.record()
		}
		x, e := s.scopeNow(b.name, "")
		if e != nil {
			return nil, nil, e
		}
		r := RecoveryRoot{Kind: "bucket", ID: b.name, Commitment: x.state, Objects: len(x.d.Entries), Versions: len(x.rows)}
		if x.leftOut != nil {
			r.Uploads = x.leftOut.Uploads
		}
		settings = append(settings, rb)
		roots = append(roots, r)
	}
	return settings, roots, nil
}
func TestBacklogStreamingNamespaceCut3309(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for i := 0; i < 16; i++ {
		b := fmt.Sprintf("ns-%02d", i)
		must(s.CreateBucket(b))
		if i%3 == 0 {
			must(s.KeepVersions(b))
		}
		if i%4 == 0 {
			_, e = s.CreateMultipartUpload(b, "upload", "", nil)
			must(e)
		}
	}
	must(s.CreateBucket("empty"))
	l, e := parseLifecycleXML([]byte(`<LifecycleConfiguration><Rule><ID>r</ID><Status>Enabled</Status><Filter><Prefix>old/</Prefix></Filter><Expiration><Days>30</Days></Expiration></Rule></LifecycleConfiguration>`))
	must(e)
	must(s.SetLifecycle("ns-00", l))
	root := filepath.Join(runtime.GOROOT(), "src")
	var paths []string
	e = filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		if fi.Mode().IsRegular() && fi.Size() > 0 && fi.Size() < 256<<10 {
			paths = append(paths, p)
			if len(paths) >= 512 {
				return fs.SkipAll
			}
		}
		return nil
	})
	must(e)
	if len(paths) != 512 {
		t.Fatal("actual Go source inventory", len(paths))
	}
	hash := sha256.New()
	for i, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		rel, e := filepath.Rel(root, p)
		must(e)
		hash.Write([]byte(rel))
		hash.Write(b)
		bucket := fmt.Sprintf("ns-%02d", i%16)
		if i%5 == 0 && len(b) > 2 {
			_, e = s.PutObject(bucket, rel, b[:len(b)/2], "application/octet-stream", nil)
			must(e)
		}
		_, e = s.PutObject(bucket, rel, b, "application/octet-stream", nil)
		must(e)
	}
	t.Logf("actual Go source files=%d inventory digest=%x", len(paths), hash.Sum(nil))
	oldB, oldR, e := recoveredOldBuckets3299(s)
	must(e)
	newB, newR, seq, _, e := priorRecoveryBuckets3303(s)
	must(e)
	if !reflect.DeepEqual(oldB, newB) || !reflect.DeepEqual(oldR, newR) {
		t.Fatal("exact bucket digest/settings mismatch")
	}
	p, e := s.recoveryState()
	must(e)
	var planBuckets []RecoveryRoot
	for _, r := range p.Roots {
		if r.Kind == "bucket" {
			planBuckets = append(planBuckets, r)
		}
	}
	if p.JournalSeq != seq || !reflect.DeepEqual(p.Settings.Buckets, oldB) || !reflect.DeepEqual(planBuckets, oldR) {
		t.Fatal("actual recovery plan did not use exact namespace cut")
	}

	// Measure independent local allocation/work; no device throughput claim.
	for _, mode := range []string{"old", "new", "new", "old"} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		if mode == "old" {
			x, y, e := recoveredOldBuckets3299(s)
			must(e)
			if !reflect.DeepEqual(x, oldB) || !reflect.DeepEqual(y, oldR) {
				t.Fatal("old repeated")
			}
		} else {
			x, y, _, _, e := priorRecoveryBuckets3303(s)
			must(e)
			if !reflect.DeepEqual(x, oldB) || !reflect.DeepEqual(y, oldR) {
				t.Fatal("new repeated")
			}
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&b)
		t.Logf("actual namespace %s wall=%v total_alloc=%d", mode, elapsed, b.TotalAlloc-a.TotalAlloc)
	}
	// The immutable views and settings precede both acknowledged writes, even
	// though digest construction occurs after the writers finish.
	previous := testHook
	fired := false
	testHook = func(point string) {
		if point == "test-reference-cut-3303" && !fired {
			fired = true
			for _, b := range []string{"ns-00", "ns-15"} {
				_, e := s.PutObject(b, "after-cut", []byte(strings.Repeat(b, 32)), "", nil)
				must(e)
			}
		}
	}
	defer func() { testHook = previous }()
	cutB, cutR, cutSeq, _, e := priorRecoveryBuckets3303(s)
	testHook = previous
	if !fired {
		t.Fatal("actual cut hook not exercised")
	}
	must(e)
	if cutSeq != seq || !reflect.DeepEqual(cutB, oldB) || !reflect.DeepEqual(cutR, oldR) {
		t.Fatal("namespace cut moved")
	}
	_, nowR, e := recoveredOldBuckets3299(s)
	must(e)
	changed := 0
	for i, r := range oldR {
		if r.Commitment != nowR[i].Commitment {
			changed++
		}
	}
	if changed != 2 {
		t.Fatal("expected two later bucket histories", changed)
	}
	_, later := s.journalEnd()
	if later <= cutSeq {
		t.Fatal("later acknowledged data not after captured sequence")
	}
}

func priorRecoveryBuckets3303(s *Store) ([]RecoveryBucket, []RecoveryRoot, uint64, time.Time, error) {
	c, e := s.captureRecoveryNamespace()
	if e != nil {
		return nil, nil, 0, time.Time{}, e
	}
	defer c.close()
	fireTestHook("test-reference-cut-3303")
	out, e := s.recoveryNamespaceRoots(c)
	return c.buckets, out, c.seq, c.taken, e
}
