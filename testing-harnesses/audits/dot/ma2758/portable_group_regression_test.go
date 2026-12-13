package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

// Sealing adds an index and trailer but does not make any record obsolete.
// A full group of small frames must not keep cycling after reopen.
func TestAuditFullAuthorityGroupIgnoresSealBytes(t *testing.T) {
	b9Grouped(t, 8<<10)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	const items = 512
	frames := make([][]byte, items)
	expected := make(map[[32]byte][]byte, items)
	for i := range frames {
		var a [8]byte
		binary.LittleEndian.PutUint64(a[:], uint64(i))
		hash := sha256.Sum256(a[:])
		r := authRecord{SHA: hash, Gen: 1, Size: 64, Form: authFormPin, Pieces: []authPiece{{SHA: sha256.Sum256([]byte{byte(i), byte(i >> 8), 0x3c}), Len: 64}}}
		data, e := r.marshal()
		mustOK(t, e)
		frames[i] = agFrame(agRecordFrame, data)
		expected[hash] = data
	}
	s.auth.pubMu.Lock()
	e = s.agAppend(frames, nil)
	s.auth.pubMu.Unlock()
	mustOK(t, e)
	if len(b9Groups(t, dir)) < 4 {
		t.Fatal("fixture did not create full groups")
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	for i := 0; i < 3; i++ {
		r, e := re.agCompact(false)
		mustOK(t, e)
		if r.Compacted != 0 || r.FramesCopied != 0 {
			t.Fatalf("pass %d rewrote full groups containing only current records: %+v", i, r)
		}
	}
	for id, want := range expected {
		got, known, e := re.agLoadRecord(id)
		mustOK(t, e)
		if !known || !bytes.Equal(got, want) {
			t.Fatal("record differs after repeated maintenance", id)
		}
	}
}
