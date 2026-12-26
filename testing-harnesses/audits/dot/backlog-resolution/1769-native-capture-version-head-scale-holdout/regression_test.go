package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativeCaptureVersionHeadScale1769(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	s.writeSnapCatalogs = true
	for _, b := range []string{"ordinary", "versioned", "background"} {
		ok(s.CreateBucket(b))
	}
	ok(s.KeepVersions("versioned"))
	for i := range 4096 {
		key := fmt.Sprintf("p/key-%05d", i)
		for g := range 4 {
			_, e = s.PutObject("versioned", key, []byte(fmt.Sprintf("body-%d-%d", i, g)), "", nil)
			ok(e)
		}
		_, e = s.PutObject("ordinary", key, []byte(fmt.Sprintf("body-%d-3", i)), "", nil)
		ok(e)
		if i%16 == 0 {
			ok(s.DeleteObject("versioned", key))
			ok(s.DeleteObject("ordinary", key))
		}
	}
	want := oracleHead1759(t, s, "versioned", "p")
	var results []*CaptureResult
	for trial := range 3 {
		for _, versioned := range []bool{trial%2 == 0, trial%2 != 0} {
			bucket := "ordinary"
			if versioned {
				bucket = "versioned"
			}
			var stop atomic.Bool
			done := make(chan struct{})
			var lat []int64
			var writeErr error
			go func() {
				defer close(done)
				for i := 0; !stop.Load(); i++ {
					start := time.Now()
					_, e := s.PutObject("background", fmt.Sprintf("key/%03d", i%64), []byte(fmt.Sprint(i)), "", nil)
					if e != nil {
						writeErr = e
						return
					}
					lat = append(lat, time.Since(start).Nanoseconds())
					time.Sleep(250 * time.Microsecond)
				}
			}()
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			c, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "head-scale", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: bucket, Prefix: "p"}}}, func() {})
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			stop.Store(true)
			<-done
			ok(writeErr)
			ok(e)
			m := c.Members[0]
			if m.Files != 3840 || versioned && m.VersionHead != want || !versioned && m.VersionHead != "" {
				t.Fatal(m)
			}
			cat, e := s.snapCatalogAt(m.ID)
			ok(e)
			if cat == nil {
				t.Fatal("qualifying catalog absent")
			}
			d, frame, e := s.readSnapshotFrame(m.ID)
			ok(e)
			sum := sha256.Sum256(frame)
			if hex.EncodeToString(sum[:]) != m.Commitment || len(d.Entries) != 3840 {
				t.Fatal("descriptor")
			}
			for _, i := range []int{1, 17, 2049, 4095} {
				f, e := s.SnapshotOpenFile(m.ID, fmt.Sprintf("p/key-%05d", i))
				ok(e)
				p := make([]byte, f.Size)
				_, e = f.ReadAt(p, 0)
				ok(e)
				if string(p) != fmt.Sprintf("body-%d-3", i) {
					t.Fatal(p)
				}
			}
			slices.Sort(lat)
			var p95, max int64
			if len(lat) > 0 {
				p95 = lat[(len(lat)-1)*95/100]
				max = lat[len(lat)-1]
			}
			t.Logf("witnessScale1769 trial=%d versioned=%t wall_ns=%d pause_us=%d alloc=%d background_writes=%d write_p95_ns=%d write_max_ns=%d", trial, versioned, elapsed.Nanoseconds(), c.Pause, b.TotalAlloc-a.TotalAlloc, len(lat), p95, max)
			results = append(results, c)
		}
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	for _, c := range results {
		got, e := s.CaptureAt(c.Series, c.Generation, true)
		ok(e)
		if got.Commitment != c.Commitment || len(got.Missing) != 0 || got.Members[0].VersionHead != c.Members[0].VersionHead {
			t.Fatal(got)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func oracleHead1759(t *testing.T, s *Store, bucket, prefix string) string {
	t.Helper()
	x, e := s.scopeNow(bucket, prefix)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	enc := json.NewEncoder(h)
	list := prefix
	if list != "" {
		list += "/"
	}
	enc.Encode([]string{"zeros3-s3-version-head-v1", bucket, list})
	i, j := 0, 0
	for i < len(x.d.Entries) || j < len(x.rows) {
		if i < len(x.d.Entries) && (j == len(x.rows) || x.d.Entries[i].Key <= x.rows[j].Key) {
			v := x.d.Entries[i]
			enc.Encode([]string{v.Key, "object", v.ManifestUUID, v.ManifestSHA256})
			i++
			for j < len(x.rows) && x.rows[j].Key == v.Key {
				j++
			}
			continue
		}
		k := x.rows[j].Key
		var last *scopeRow
		for j < len(x.rows) && x.rows[j].Key == k {
			if x.rows[j].VersionID == x.rows[j].ManifestUUID {
				last = &x.rows[j]
			}
			j++
		}
		if last != nil {
			kind := "history-only"
			if last.Size == 0 && last.ContentType == versionMarkerType {
				kind = "marker"
			}
			enc.Encode([]string{k, kind, last.VersionID, last.ManifestSHA256})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
