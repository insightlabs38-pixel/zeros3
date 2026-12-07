package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMA611ManifestReadCases(t *testing.T) {
	dir := t.TempDir()
	var scratch []byte
	for _, n := range []int{0, 1, 1024, 4095, 4096, 4097, 1 << 20} {
		p := filepath.Join(dir, fmt.Sprint(n))
		b := b4Body(611000+n, n)
		mustOK(t, os.WriteFile(p, b, 0644))
		want, e := os.ReadFile(p)
		mustOK(t, e)
		got, e := readManifestScan611(p, &scratch)
		mustOK(t, e)
		if !bytes.Equal(want, got) {
			t.Fatalf("not byte exact size %d", n)
		}
	}
	for _, p := range []string{dir, filepath.Join(dir, "missing")} {
		_, want := os.ReadFile(p)
		_, got := readManifestScan611(p, &scratch)
		if want == nil || got == nil || want.Error() != got.Error() {
			t.Fatalf("error changed: %v vs %v", want, got)
		}
	}
}

func TestMA611ManifestFreshAndOwned(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	s, dir := df49LooseStore(t)
	defer s.Close()
	for i := 0; i < 2; i++ {
		_, e := s.PutObject("b", fmt.Sprint(i), b4Body(611111+i, 1024*(1+i)), "application/octet-stream", nil)
		mustOK(t, e)
	}
	entries, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	if len(entries) != 2 {
		t.Fatal("need two real manifests")
	}
	var scratch []byte
	hash := func(v snapshotEntryV1) [32]byte { x, e := decodeHexSHA256(v.ManifestSHA256); mustOK(t, e); return x }
	first, second := entries[0], entries[1]
	var h packHandles
	defer h.close()
	a := s.analyzeManifestScan611(first.ManifestUUID, hash(first), &h, &scratch)
	base := s.analyzeManifest(first.ManifestUUID, hash(first), &h)
	if !a.ok || !reflect.DeepEqual(a, base) || len(scratch) != 4096 {
		t.Fatal("loose closure did not match stock")
	}
	b := s.analyzeManifestScan611(second.ManifestUUID, hash(second), &h, &scratch)
	if !b.ok || b.sha == a.sha || !reflect.DeepEqual(a, base) {
		t.Fatal("captured closure aliases worker scratch")
	}
	p := filepath.Join(dir, "manifests", first.ManifestUUID+".json")
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	var m manifestV1
	mustOK(t, unmarshalManifest(raw, &m))
	m.ContentType = "application/x-zero-owned-manifest-test"
	j, e := json.Marshal(m)
	mustOK(t, e)
	native, e := encodeBinaryManifest(m)
	mustOK(t, e)
	next := filepath.Join(dir, "manifest-switch")
	for _, contents := range [][]byte{j, native} {
		mustOK(t, os.WriteFile(next, contents, 0644))
		mustOK(t, os.Rename(next, p))
		refreshed := s.analyzeManifestScan611(first.ManifestUUID, hash(first), &h, &scratch)
		reference := s.analyzeManifest(first.ManifestUUID, hash(first), &h)
		if !reflect.DeepEqual(refreshed, reference) || !refreshed.ok || refreshed.sha != sha256.Sum256(contents) ||
			refreshed.sha == hash(first) || !bytes.Equal(refreshed.sums, a.sums) || !reflect.DeepEqual(refreshed.ends, a.ends) {
			t.Fatalf("fresh inode or decoder differs: binary=%t candidate=%+v reference=%+v equalOld=%t", bytes.HasPrefix(contents, []byte(manifestBinMagic)), refreshed, reference, refreshed.sha == hash(first))
		}
	}
	mustOK(t, os.WriteFile(next, raw, 0644))
	mustOK(t, os.Rename(next, p))
	fb07AddRawPack(t, s, raw)
	var bypass []byte
	got, proven, e := s.loadManifestBytesScan611(first.ManifestUUID, hash(first), &h, &bypass)
	mustOK(t, e)
	if !proven || bypass != nil || !bytes.Equal(got, raw) {
		t.Fatal("packed record did not bypass scratch")
	}
	r, e := s.computeReachability(true)
	mustOK(t, e)
	if !r.OK() {
		t.Fatal("whole native proof changed")
	}
}
