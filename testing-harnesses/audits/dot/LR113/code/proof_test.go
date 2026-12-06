package main

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestLR113PortableProof(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	lr113Catalog(t, s, "paged", 3, 192)
	list, e := s.listSnapshots()
	if e != nil || len(list) != 3 {
		t.Fatal(e, len(list))
	}
	for _, a := range list {
		frame, e := encodeSnapshotDescriptor(a)
		if e != nil {
			t.Fatal(e)
		}
		digest, e := hashPortableSnapshot113(a)
		if e != nil || digest != sha256.Sum256(frame) {
			t.Fatal("portable digest differs", e)
		}
		a.CreatedAt = time.Unix(123456, 123456).UTC()
		a.Entries[0].Key = "<node>&\tquotation\"雪"
		frame, e = encodeSnapshotDescriptor(a)
		if e != nil {
			t.Fatal(e)
		}
		if h, e := hashPortableSnapshot113(a); e != nil || h != sha256.Sum256(frame) {
			t.Fatal("JSON escaping or CRC differs", e)
		}
	}
	file := filepath.Join(s.root, "snapshots", list[1].SnapshotID+".snap")
	raw, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	current, e := decodeSnapshotPageIndex(raw)
	if e != nil {
		t.Fatal(e)
	}
	current.legacy[31] ^= 1
	data := encodeSnapshotPageIndex(current)
	if e = os.WriteFile(file, data, 0600); e != nil {
		t.Fatal(e)
	}
	old, issues := s.scanSnapshots()
	var x, y []snapshotSummary
	_, hashIssue := s.scanSnapshotsRead113(nil, func(d snapshotDescriptorV1) { x = append(x, summarizeSnapshot(d)) }, true, false)
	_, reuseIssue := s.scanSnapshotsRead113(nil, func(d snapshotDescriptorV1) { y = append(y, summarizeSnapshot(d)) }, true, true)
	if len(issues) != 1 || len(old) != 2 || !reflect.DeepEqual(issues, hashIssue) || !reflect.DeepEqual(issues, reuseIssue) || !reflect.DeepEqual(x, y) {
		t.Fatal("corrupt descriptor issue changed", issues, hashIssue, reuseIssue)
	}
	if _, e = s.listSnapshots(); !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal(e)
	}
}
