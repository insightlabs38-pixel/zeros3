package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA1496CapCliffInNativeReadIndexCache(t *testing.T) {
	g1CDCSpecific(t, "layout")
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	objs := map[string][]byte{}
	for i := range 24 {
		objs[fmt.Sprintf("record-%03d", i)] = genRandomBytes(int64(621+i*3), 110000+i*1609)
	}
	b5PutAll(t, s, objs)
	s.sealSegments()
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	var wire []byte
	for _, pk := range s.packSnap().packs {
		f, e := os.Open(pk.path)
		mustOK(t, e)
		b, e := buildRemoteReadIndex(f, pk.size, pk.id, 0)
		mustOK(t, e)
		mustOK(t, f.Close())
		if len(b) > len(wire) {
			wire = b
		}
	}
	mustOK(t, s.Close())
	stored, e := parseRemoteReadIndex(wire)
	mustOK(t, e)
	want := stored.entries[len(stored.entries)/2]
	n := len(stored.entries)
	limit := int(remoteReadIndexCacheBytes)
	fit := limit/(len(wire)+40*n) - 32
	cliff := limit/(len(wire)+4*n) - 16
	if fit < 128 || cliff <= fit+32 || cliff > 6000 {
		t.Fatal("fixture outside bounded experiment", n, fit, cliff)
	}
	sb := t.TempDir()
	body := make([]byte, packHeaderSize+len(wire))
	copy(body[packHeaderSize:], wire)
	seed := filepath.Join(sb, "fixture")
	mustOK(t, os.WriteFile(seed, body, 0600))
	sum := sha256.Sum256(wire)
	remote := &remoteBody{side: remoteSidecar{ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: hex.EncodeToString(sum[:])}}
	paths := make([]string, cliff+1024)
	for i := range paths {
		paths[i] = filepath.Join(sb, fmt.Sprintf("stub-%05d", i))
		mustOK(t, os.Link(seed, paths[i]))
	}
	reset := func() {
		remoteReadIndexes.Lock()
		clear(remoteReadIndexes.m)
		remoteReadIndexes.order = nil
		remoteReadIndexes.used = 0
		remoteReadIndexes.Unlock()
		ma1496OnRead = nil
	}
	defer func() { reset(); ma1496EntryBytes = 0 }()
	type arm struct {
		name string
		row  int64
	}
	arms := []arm{{"wire", 0}, {"full40", 40}, {"offset4", 4}}
	for _, shape := range []string{"fits", "capacity-cycle", "shift"} {
		width := cliff
		if shape == "fits" {
			width = fit
		}
		tape := make([]int, 3*width)
		for i := range tape {
			ix := i % width
			if shape == "shift" {
				ix += 256 * (i / width)
			}
			tape[i] = ix
		}
		for pi := range 2 {
			for ai := range 3 {
				current := arms[(pi+ai)%3]
				reset()
				ma1496EntryBytes = current.row
				var loads, bytesRead, peakUsed = 0, 0, int64(0)
				peakN := 0
				ma1496OnRead = func(size int) { loads++; bytesRead += size }
				for _, i := range tape {
					r := remote.readIndex(paths[i])
					if r == nil {
						t.Fatal("verified local index unavailable", i)
					}
					row, ok := r.find(want.off)
					if !ok || row.kind != want.kind || !bytes.Equal(row.data, want.data) {
						t.Fatal("native cached index returned wrong row", i)
					}
					if remoteReadIndexes.used > int64(limit) {
						t.Fatal("budget exceeded on non-oversize inputs", remoteReadIndexes.used)
					}
					peakUsed = max(peakUsed, remoteReadIndexes.used)
					peakN = max(peakN, len(remoteReadIndexes.m))
				}
				t.Logf("MA1496 exact shape=%s pair=%d charge=%s requests=%d width=%d wire=%d rows=%d loads=%d bytes=%d peak_used=%d peak_entries=%d",
					shape, pi, current.name, len(tape), width, len(wire), n, loads, bytesRead, peakUsed, peakN)
			}
		}
	}
}
