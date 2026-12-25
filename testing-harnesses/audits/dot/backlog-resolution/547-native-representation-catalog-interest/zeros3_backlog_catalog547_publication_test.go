package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogCatalog547Publication(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "elf116-corpus/zstd-1.5.6.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	put := func(key string) manifestV1 {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		ent, e := s.lookupObject("b", key)
		if e != nil {
			t.Fatal(e)
		}
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		return m
	}
	src, dst := put("src"), put("dst")
	if e = s.repBuild(src); e != nil {
		t.Fatal("actual source representation", e)
	}
	// While the derived catalog is being rebuilt (as in repEnsure), publish
	// another legitimate representation root for exact byte-identical content.
	// The second native file listing must notice it and fall back.
	s.repInvalidate()
	s.rep.buildMu.Lock()
	calls := 0
	live, files, e := s.repLiveRootFiles(func() ([]string, error) {
		calls++
		if calls == 2 {
			done := make(chan bool, 1)
			go func() { done <- s.repCloneRoot(src.ManifestUUID, dst) }()
			if !<-done {
				return nil, fmt.Errorf("valid native clone publication failed")
			}
		}
		return s.repRootFiles()
	})
	s.rep.buildMu.Unlock()
	if e != nil || calls != 3 || !live[src.ManifestUUID] || !live[dst.ManifestUUID] || len(files) != 2 {
		t.Fatalf("original live-first fallback must see new root: calls=%d files=%v err=%v", calls, files, e)
	}
	s.repEnsure()
	if !s.rep.built.Load() {
		t.Fatal("actual catalog rebuild")
	}
	for _, k := range []string{"src", "dst"} {
		ent, m, e := s.headServed("b", k)
		if e != nil || ent.size != int64(len(b)) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, b) {
			t.Fatal("exact original", k, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
