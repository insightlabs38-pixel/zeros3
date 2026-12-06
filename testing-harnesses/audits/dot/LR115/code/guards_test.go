package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLR115WriterPreservesFallbackAndStrictComparison(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	d := lr115ColdDesc(128)
	l, e := encodeSnapshotDescriptor(d)
	if e != nil {
		t.Fatal(e)
	}
	p, e := json.Marshal(d)
	if e != nil {
		t.Fatal(e)
	}
	digest := lr115Digest(p)
	if digest != sha256.Sum256(l) {
		t.Fatal("portable hash mismatch")
	}
	native, e := s.buildSnapshotPages(d, l)
	if e != nil {
		t.Fatal(e)
	}
	var c lr115PageCounts
	got, e := s.lr115BuildPages(d, p, nil, digest, &bytes.Buffer{}, &c, nil)
	if e != nil || !bytes.Equal(got, native) {
		t.Fatal("native paged index mismatch", e)
	}
	if _, _, e = s.decodeStoredSnapshot(got, nil); e != nil {
		t.Fatal(e)
	}
	i, e := decodeSnapshotPageIndex(got)
	if e != nil {
		t.Fatal(e)
	}
	fp := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(i.root[:]))
	if e = os.WriteFile(fp, []byte("damaged test page"), 0600); e != nil {
		t.Fatal(e)
	}
	_, oldErr := s.buildSnapshotPages(d, l)
	_, newErr := s.lr115BuildPages(d, p, nil, digest, &bytes.Buffer{}, &c, nil)
	if !errors.Is(oldErr, errSnapshotCorrupt) || !errors.Is(newErr, errSnapshotCorrupt) || oldErr.Error() != newErr.Error() {
		t.Fatal("writer hid stored page damage", oldErr, newErr)
	}
	d = lr115ColdDesc(1)
	d.Entries[0].Key = strings.Repeat("a", metaPageKeyMax+1)
	l, e = encodeSnapshotDescriptor(d)
	if e != nil {
		t.Fatal(e)
	}
	p, e = json.Marshal(d)
	if e != nil {
		t.Fatal(e)
	}
	c = lr115PageCounts{}
	got, e = s.lr115BuildPages(d, p, nil, lr115Digest(p), &bytes.Buffer{}, &c, nil)
	if e != nil || !bytes.Equal(got, l) || c.visits != 0 {
		t.Fatal("flat fallback changed", e, c)
	}
}
