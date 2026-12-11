package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

type ma1498Meter struct {
	r           io.ReaderAt
	phase       int
	calls, read [4]int64
}

func (m *ma1498Meter) ReadAt(p []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(p, off)
	m.calls[m.phase]++
	m.read[m.phase] += int64(n)
	return n, e
}
func TestMA1498ReadIndexBuildIO(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, shape := range []string{"raw", "blocked", "native"} {
		objs := map[string][]byte{}
		for i := range 20 {
			n := 260000 + i*2789
			key := fmt.Sprintf("object-%03d", i)
			if shape == "raw" || i%7 == 0 {
				objs[key] = genRandomBytes(int64(514+i*71), n)
			} else {
				objs[key] = b5Text(uint64(321+i*351), n)
			}
		}
		var dir string
		if shape == "native" {
			dir = df23Native(t, objs)
		} else {
			dir = t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			b5PutAll(t, s, objs)
			s.sealSegments()
			mustOK(t, s.Close())
			if shape == "blocked" {
				b5Repack(t, dir, repackOptions{BlockLog: 14})
			}
		}
		s, e := OpenStore(dir)
		mustOK(t, e)
		got := 0
		for _, pk := range s.packSnap().packs {
			if pk.open {
				continue
			}
			f, e := os.Open(pk.path)
			mustOK(t, e)
			m := ma1498Meter{r: f}
			ma1498Phase = func(phase int) { m.phase = phase }
			wire, e := buildRemoteReadIndex(&m, pk.size, pk.id, 0)
			mustOK(t, e)
			ma1498Phase = nil
			control, e := buildRemoteReadIndex(f, pk.size, pk.id, 0)
			mustOK(t, e)
			mustOK(t, f.Close())
			if !bytes.Equal(wire, control) {
				t.Fatal("ReadAt meter changed proved sidecar", shape)
			}
			if len(wire) == 0 {
				continue
			}
			ri, e := parseRemoteReadIndex(wire)
			mustOK(t, e)
			got += len(ri.entries)
			if m.read[1] != pk.size-packFooterSize {
				t.Fatal("full body verification read geometry changed", shape, m.read[1], pk.size)
			}
			t.Logf("MA1498 exact shape=%s pack=%d indexed_records=%d layout_calls=%d layout_bytes=%d hash_calls=%d hash_bytes=%d cite_calls=%d cite_bytes=%d emit_calls=%d emit_bytes=%d wire=%d wire_sha=%x", shape, pk.size, len(ri.entries), m.calls[0], m.read[0], m.calls[1], m.read[1], m.calls[2], m.read[2], m.calls[3], m.read[3], len(wire), sha256.Sum256(wire))
		}
		if got == 0 {
			t.Fatal("no index emitted", shape)
		}
		mustOK(t, s.Close())
	}
}
