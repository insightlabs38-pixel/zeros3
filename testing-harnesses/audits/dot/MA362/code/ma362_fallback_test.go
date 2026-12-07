package main

import (
	"bytes"
	"os"
	"testing"
)

func TestMA362OffloadedSpanFallback(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old, oldSmall := remoteReadIndexBuild, smallObjectSegments
	remoteReadIndexBuild = false
	smallObjectSegments = false
	defer func() { remoteReadIndexBuild = old; smallObjectSegments = oldSmall }()
	server := newDF22Remote(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	body := b5Text(362, 3<<20)
	b5PutAll(t, s, map[string][]byte{"body": body})
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	b5Repack(t, dir, repackOptions{BlockLog: 14})
	if _, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	s = df23Offload(t, dir, server, "")
	defer s.Close()
	blocked, _ := b5BlockedLocs(s)
	if len(blocked) == 0 {
		t.Fatal("fixture has no blocked chunks")
	}
	entry, man, err := s.headServed("b", "body")
	if err != nil || entry.size != int64(len(body)) {
		t.Fatal(err)
	}
	seen := make(map[[32]byte]int)
	s.packTrace = &packTrace{OnRecord: func(sum *[32]byte, _ int32, _ int64, _ uint32, _ uint32, _ byte, _ int64, _ int64) { seen[*sum]++ }}
	var examples, records int
	for i := 0; i < man.chunkCount(); i++ {
		start, length := man.start(i), man.length(i)
		if length < 4096 {
			continue
		}
		sum := man.sum(i)
		st := s.packSnap()
		loc, ok := packPrimary(s, st, nil, sum, length)
		if !ok || !isBlockedCodec(loc.codec) {
			continue
		}
		remote := remoteBodyAt(st.packs[loc.pack].path)
		if remote == nil || remote.side.ReadIndexBytes != 0 {
			continue
		}
		delete(seen, sum)
		beforeRun := s.packTrace.Chunks.Load()
		off := start + 37
		rd := s.openServedReader(man, byteRange{off, off + 2047})
		data, err := rd.next()
		rd.close()
		if err != nil || !bytes.Equal(data, body[off:off+2048]) {
			t.Fatal(i, err, "inexact fallback")
		}
		proofs := seen[sum] + int(s.packTrace.Chunks.Load()-beforeRun)
		if proofs == 0 {
			continue
		}
		records += proofs
		examples++
		if examples == 4 {
			break
		}
	}
	t.Logf("eligible fresh partials %d; successful whole target record proofs %d", examples, records)
	if examples == 0 {
		t.Fatal("no remote whole fallback reached")
	}
	if os.Getenv("MA362_EXPECT") == "selected" && records != examples {
		t.Fatal("fallback read twice", records, examples)
	}
	if os.Getenv("MA362_EXPECT") == "stock" && records < examples {
		t.Fatal("missing read", records, examples)
	}
}
