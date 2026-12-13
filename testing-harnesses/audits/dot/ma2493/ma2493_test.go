package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA2493MixedRawCompressedWholeProof(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	text := bytes.Repeat([]byte("the saved payload differs from its logical verified contents record by record\n"), 11222)
	bodies := [][]byte{text, b4Body(2493, 896<<10)}
	for j, d := range bodies {
		_, e = s.PutObject("b", fmt.Sprintf("obj-%d", j), d, "application/octet-stream", nil)
		mustOK(t, e)
	}
	s.sealSegments()
	mustOK(t, s.Close())
	_, e = repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true})
	mustOK(t, e)
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	var raw, compressed int
	for _, p := range s.packSnap().packs {
		_, entries, e := statPackFile(p.path)
		mustOK(t, e)
		for _, x := range entries {
			if x.codec == packCodecRaw {
				raw++
			} else if x.codec == packCodecDeflate || x.codec == packCodecPreset || isBlockedCodec(x.codec) {
				compressed++
			}
		}
	}
	if raw == 0 || compressed == 0 {
		t.Fatal("fixture lacked mixed raw and compressed records", raw, compressed)
	}
	for _, workers := range []string{"1", "4"} {
		t.Setenv("ZEROS3_MAINT_WORKERS", workers)
		r, e := s.Verify(true)
		mustOK(t, e)
		if !r.OK() || r.CurrentRootCount != 2 {
			t.Fatalf("bad proof %+v", r)
		}
	}
	for j, want := range bodies {
		_, got, e := s.GetObject("b", fmt.Sprintf("obj-%d", j))
		mustOK(t, e)
		if !bytes.Equal(want, got) {
			t.Fatal("ordinary object differs", j)
		}
	}
}
