package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMA613PackedWorkerOwnership(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	s, dir := df49LooseStore(t)
	defer s.Close()
	const n = 4
	for i := range n {
		s.writeBinaryManifests = (i%2 == 1)
		_, e := s.PutObject("b", fmt.Sprintf("k-%02d", i), b4Body(613000+i, (i+1)*1024), "application/octet-stream", nil)
		mustOK(t, e)
	}
	entries, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	if len(entries) != n {
		t.Fatal("four distinct true manifests required")
	}
	b, e := s.newPackBuilder(tierHot, nil, n)
	mustOK(t, e)
	var sums [n][32]byte
	for i, r := range entries {
		p, e := os.ReadFile(filepath.Join(dir, "manifests", r.ManifestUUID+".json"))
		mustOK(t, e)
		if (i%2 == 1) != bytes.HasPrefix(p, []byte(manifestBinMagic)) {
			t.Fatal("did not exercise both serializers")
		}
		sum := sha256.Sum256(p)
		if fmt.Sprintf("%x", sum) != r.ManifestSHA256 {
			t.Fatal("invalid native fixture identity")
		}
		sums[i] = sum
		if i < 2 {
			b.Add(sum, p)
			continue
		}
		var w bytes.Buffer
		z, e := flate.NewWriter(&w, flate.DefaultCompression)
		mustOK(t, e)
		_, e = z.Write(p)
		mustOK(t, e)
		mustOK(t, z.Close())
		b.addEncoded(sum, len(p), w.Bytes(), packCodecDeflate)
	}
	path, rows, e := b.Finish()
	mustOK(t, e)
	_, e = s.publishPackExact(tierHot, path, rows, &b.sum)
	mustOK(t, e)
	var h packHandles
	var packed packDataScratch165
	var loose []byte
	packed.limit = 4096
	h.data165 = &packed
	defer h.close()
	var saved, want [n]*reachManifest
	for i, r := range entries {
		want[i] = s.analyzeManifest(r.ManifestUUID, sums[i], nil)
		saved[i] = s.analyzeManifestScan611(r.ManifestUUID, sums[i], &h, &loose)
		if !saved[i].ok || saved[i].sha != sums[i] || !reflect.DeepEqual(saved[i], want[i]) || loose != nil {
			t.Fatal("exact packed native path failed")
		}
	}
	if len(packed.stored) == 0 || len(packed.decoded) == 0 {
		t.Fatal("raw and compressed were not actually reused")
	}
	for i := range saved {
		if !reflect.DeepEqual(saved[i], want[i]) {
			t.Fatal("retained manifest aliases reusable record bytes")
		}
	}
	rr, e := s.computeReachability(true)
	mustOK(t, e)
	if !rr.OK() {
		t.Fatal("physical content no longer verifies")
	}
}
