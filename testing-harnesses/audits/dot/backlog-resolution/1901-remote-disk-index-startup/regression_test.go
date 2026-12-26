package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeRemoteDiskLoad1901(t *testing.T) {
	dir := t.TempDir()
	source, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	stats := &remoteStats{}
	c := openRemoteDiskCache(filepath.Join(dir, "actual"), 256<<20, stats)
	if c == nil {
		t.Fatal("native cache open")
	}
	const count = 4096
	ids := make([]remoteObjID, count)
	for i := 0; i < count; i++ {
		var x [8]byte
		binary.LittleEndian.PutUint64(x[:], uint64(i))
		d := sha256.Sum256(x[:])
		copy(ids[i][:], d[:12])
		at := (i * 997) % (len(source) - int(remotePageBytes))
		c.put(ids[i], 0, source[at:at+int(remotePageBytes)], 1)
	}
	if c.pages != count || len(c.ext) != count {
		t.Fatalf("actual pages/extent %d/%d", c.pages, len(c.ext))
	}
	for i := 0; i < count; i += 67 {
		at := (i * 997) % (len(source) - int(remotePageBytes))
		out, ok := c.get(ids[i], 0, int(remotePageBytes), 1)
		if !ok || !bytes.Equal(out, source[at:at+int(remotePageBytes)]) {
			t.Fatal("original verified page")
		}
	}
	c.close()
	idx := filepath.Join(dir, "actual", remoteDiskIndex)
	fixtureLoad := func(path string, shared, stock bool) *remoteDiskCache {
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		s := &remoteDiskCache{index: f, shared: shared, at: map[remoteDiskKey]uint32{}}
		var ok bool
		if stock {
			ok = s.stockLoad1901()
		} else {
			ok = s.load()
		}
		if !ok {
			t.Fatal("index load")
		}
		s.index = nil
		return s
	}
	equal := func(a, b *remoteDiskCache) bool {
		return a.clock == b.clock && a.pages == b.pages && reflect.DeepEqual(a.at, b.at) && reflect.DeepEqual(a.ext, b.ext) && reflect.DeepEqual(a.free, b.free)
	}
	want := fixtureLoad(idx, false, true)
	got := fixtureLoad(idx, false, false)
	if !equal(got, want) {
		t.Fatal("actual native index mismatch")
	}
	if shared := fixtureLoad(idx, true, false); !equal(shared, want) {
		t.Fatal("shared unchanged")
	}
	rc := openRemoteDiskCache(filepath.Join(dir, "actual"), 256<<20, &remoteStats{})
	if rc == nil {
		t.Fatal("reopen actual")
	}
	for i := 0; i < count; i += 67 {
		at := (i * 997) % (len(source) - int(remotePageBytes))
		out, ok := rc.get(ids[i], 0, int(remotePageBytes), 1)
		if !ok || !bytes.Equal(out, source[at:at+int(remotePageBytes)]) {
			t.Fatal("reopened exact original page")
		}
	}
	rc.close()
	// Separate index-only controlled geometry: native record CRC/duplicate/free/clock handling,
	// not a claim of 65536 actual resident payload pages.
	large := filepath.Join(dir, "index-only")
	var b []byte
	h := (&remoteDiskCache{clock: 100}).header()
	b = append(b, h...)
	for i := 0; i < 65536; i++ {
		var id remoteObjID
		binary.LittleEndian.PutUint64(id[:], uint64(i+1))
		e := remoteDiskExt{remoteDiskKey: remoteDiskKey{obj: id, ext: uint32(i % 13)}, mask: 1 << uint(i%8), credit: 1, since: uint32(100 + i)}
		if i%29 == 0 {
			e.mask = 0
		}
		if i%71 == 0 && i > 0 {
			e.obj = id
			e.credit = -1
		}
		b = e.append(b)
	}
	// Exact existing behavior ignores a short trailer beyond complete records.
	b = append(b, 1, 2, 3)
	if e = os.WriteFile(large, b, 0600); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{idx, large} {
		want := fixtureLoad(p, false, true)
		for pair := 0; pair < 6; pair++ {
			for j := 0; j < 2; j++ {
				stock := (pair+j)%2 == 0
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				got := fixtureLoad(p, false, stock)
				dt := time.Since(now)
				runtime.ReadMemStats(&z)
				if !equal(want, got) {
					t.Fatal("semantic load mismatch")
				}
				t.Logf("fixture=%s extents=%d pages=%d stock=%v pair=%d wall=%s alloc=%d", filepath.Base(p), len(got.ext), got.pages, stock, pair, dt, z.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	// A short later read must not publish the earlier validated window.
	f := &remoteDiskCache{at: map[remoteDiskKey]uint32{}, clock: 7}
	if f.loadExclusiveWindows(io.NewSectionReader(bytes.NewReader(b), 0, 128<<10), int64(len(b))) || f.clock != 7 || len(f.ext) != 0 || len(f.at) != 0 || len(f.free) != 0 || f.pages != 0 {
		t.Fatal("partial state publication")
	}
}
