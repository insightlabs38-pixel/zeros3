package main

import (
	"bytes"
	"io"
	"testing"
)

type lr24File struct{ Name, SHA256 string }

func lr24Read(t *testing.T, l *repLab, ent snapshotEntryV1, old []byte) {
	t.Helper()
	sum, e := decodeHexSHA256(ent.ManifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	m, e := l.s.readVerifiedManifest(ent.ManifestUUID, sum)
	if e != nil {
		t.Fatal(e)
	}
	rd := l.s.newManifestReader(m, byteRange{0, int64(len(old)) - 1})
	var all []byte
	for {
		b, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, b...)
	}
	if !bytes.Equal(old, all) {
		t.Fatal("snapshot-only chunk replay changed")
	}
}
