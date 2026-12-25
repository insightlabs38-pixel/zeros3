package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogVolLog847ActualRecycledTail(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_847_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 4<<20 {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	base, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 65536})
	if e != nil {
		t.Fatal(e)
	}
	// Exact no-log control on fresh native committed root.
	a, ai, e := s.volLogScanStock844(base.Volume, base.Gen, base.Parent, base.geo, nil)
	if e != nil {
		t.Fatal(e)
	}
	b, bi, e := s.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, nil)
	if e != nil || ai != bi || !reflect.DeepEqual(a, b) {
		t.Fatal("missing native log mismatch", e)
	}
	d, e := s.VolumeOpenSession(base.Volume, base.Gen, [16]byte{77})
	if e != nil {
		t.Fatal(e)
	}
	expected := make([]byte, 4<<20)
	apply := func(i int) {
		at := (i * 32011) % (len(raw) - 65536)
		off := (i % 16) * 65536
		data := raw[at : at+65536]
		copy(expected[off:off+65536], data)
		if _, e := d.WriteAt(data, int64(off)); e != nil {
			t.Fatal(e)
		}
		if e = d.Flush(); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 64; i++ {
		apply(i)
	}
	first, _, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	d.bg.Wait()
	spare := filepath.Join(s.volDir(first.Volume), volLogSpare)
	old, e := os.Stat(spare)
	if e != nil || old.Size() < 2<<20 {
		t.Fatal("actual native large retired spare", e)
	}
	// The next checkpoint opens the next native log using the real spare
	// created above, preserving its old allocated body. No synthetic bytes.
	apply(64)
	second, _, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	d.bg.Wait()
	apply(65)
	path := s.volLogPath(second.Volume, second.Gen)
	file, e := os.Stat(path)
	if e != nil || file.Size() < old.Size() {
		t.Fatal("actual recycled file", e)
	}
	if !os.SameFile(old, file) {
		t.Fatal("native spare was not reused")
	}
	body, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	h, info, e := s.volLogScanStock844(second.Volume, second.Gen, second.Parent, second.geo, nil)
	if e != nil || h == nil || info.Records != 1 {
		t.Fatal("original native reused-log inspection", e, info)
	}
	_, n, _, e := parseVolLogHead(body, second.Volume, second.geo)
	if e != nil {
		t.Fatal(e)
	}
	tail := body[int64(n)+info.Bytes:]
	if bytes.Equal(tail, make([]byte, len(tail))) {
		t.Fatal("did not actually exercise real stale reserve")
	}
	_, _, fast := s.volLogInspectBounded(path, second.Volume, second.Gen, second.Parent, second.geo)
	if fast {
		t.Fatal("nonzero recycled tail must retain exact stock scanner")
	}
	got, ginfo, e := s.volLogScan(second.Volume, second.Gen, second.Parent, second.geo, nil)
	if e != nil || ginfo != info || !reflect.DeepEqual(got, h) {
		t.Fatal("exact native fallback", e, info, ginfo)
	}
	t.Logf("vollog847 actual_reused_inode=%t old_size=%d new_size=%d stale_tail=%d records=%d fast=%t", os.SameFile(old, file), old.Size(), file.Size(), len(tail), info.Records, fast)
	target, _, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	if e = d.Close(); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	value, r, e := s.VolumeDigest(target.Volume, target.Gen)
	if e != nil || value != sha256.Sum256(expected) || r.Commitment() != target.Commitment() {
		t.Fatal("exact recovered native volume", e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	fmt.Println("real native recycled tail fallback and final full identity PASS")
}
