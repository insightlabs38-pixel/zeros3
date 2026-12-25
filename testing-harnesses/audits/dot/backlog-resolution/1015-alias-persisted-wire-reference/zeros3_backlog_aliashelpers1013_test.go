package main

import (
	"bytes"
	"io"
	"testing"
)

func alias119Put(t *testing.T, s *Store, b, k string, p []byte) {
	t.Helper()
	done := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested(b, k, ing, "text/plain", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
}
func alias119Read(t *testing.T, s *Store, e snapshotEntryV1) []byte {
	t.Helper()
	id, err := decodeHexSHA256(e.ManifestSHA256)
	if err != nil {
		t.Fatal(err)
	}
	sm, err := s.servedManifest(e.ManifestUUID, id)
	if err != nil {
		t.Fatal(err)
	}
	if sm.man.TotalLength != e.Size {
		t.Fatal("manifest length")
	}
	if e.Size == 0 {
		return nil
	}
	r := s.openBodyReaderFor(sm, byteRange{0, e.Size - 1}, false)
	defer r.close()
	var out []byte
	for {
		p, err := r.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p...)
	}
	if int64(len(out)) != e.Size {
		t.Fatal("body length")
	}
	return out
}
