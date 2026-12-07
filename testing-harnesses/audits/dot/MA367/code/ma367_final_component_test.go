package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"
)

func TestMA367CleanLooseReuseAndRepair(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	b := bytes.Repeat([]byte("a verified bundle payload really stays exact"), 1024)
	sum := sha256.Sum256(b)
	if err = s.casRepairPublish(sum, b); err != nil {
		t.Fatal(err)
	}
	im := s.newBundleImporter()
	defer im.close()
	if err = im.chunk(sum, b); err != nil || im.res.ChunksReused != 1 {
		t.Fatal(err, im.res.ChunksReused)
	}
	if err = os.WriteFile(s.chunkPath(sum), []byte("changed ephemeral fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = im.chunk(sum, b); err != nil || im.res.ChunksRepaired != 1 {
		t.Fatal(err, im.res.ChunksRepaired)
	}
	got, err := s.casRead(sum)
	if err != nil || !bytes.Equal(got, b) {
		t.Fatal("inexact repair", err)
	}
}
