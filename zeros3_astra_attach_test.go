package main

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"sync"
	"testing"
)

func TestAstraVerifiedDirectory(t *testing.T) {
	s := newTestStore(t)
	base := genRandomBytes(681, 4096)
	pin, err := g1Pin(s, base)
	mustOK(t, err)
	refs := []xdBaseRef{{pin, int64(len(base))}}
	spans := make([]int64, 32768)
	programs := make([][]byte, len(spans))
	var target []byte
	for i := range programs {
		n := 35 + i%7
		off := (i * 631) % (len(base) - n)
		spans[i] = int64(n)
		programs[i] = binary.AppendUvarint(binary.AppendUvarint([]byte{1, 0}, uint64(off)), uint64(n))
		target = append(target, base[off:off+n]...)
	}
	blob := df106Envelope(int64(len(target)), sha256Sum(target), refs, spans, programs)
	_, rec := df106Delta(t, s, target, blob, refs, true)
	pc := newXDProgCache(16 << 20)
	makeCtx := func() *authCtx {
		c := s.newAuthCtx()
		c.tag[0] = 4
		c.pc, c.pcGen = pc, pc.generation()
		return c
	}
	c := makeCtx()
	defer c.close()
	b, err := c.newDelta(rec, 1)
	mustOK(t, err)
	d := b.(*authDeltaBody)
	if d.directory == nil || len(d.directory.raw) != int(d.hdr.hdrLen) {
		t.Fatal("directory missing")
	}
	defer runtime.KeepAlive(d)
	raw := bytes.Clone(d.directory.raw)
	raw[len(raw)-1] ^= 1
	if c.directory(rec.SHA, raw) != nil || c.directory(rec.SHA, raw[:len(raw)-1]) != nil {
		t.Fatal("different directory")
	}
	bad := *rec
	bad.Bases = []xdBaseRef{{pin, int64(len(base) + 1)}}
	if _, err = c.newDelta(&bad, 1); err == nil {
		t.Fatal("changed bases accepted")
	}
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := makeCtx()
			defer a.close()
			other, err := a.newDelta(rec, 1)
			if err != nil {
				t.Error(err)
				return
			}
			z := other.(*authDeltaBody)
			if z.directory != d.directory || &z.hdr.frames[0] != &d.hdr.frames[0] || a.st.pieceReads.Load()+a.st.sharedHits.Load() == 0 {
				t.Error("incorrect reuse")
				return
			}
			dst := make([]byte, 1019)
			at := 1371*i + 99
			if err := authReadFull(z, dst, int64(at)); err != nil || !bytes.Equal(dst, target[at:at+len(dst)]) {
				t.Error("range", err)
			}
		}()
	}
	wg.Wait()
	for i := range 3 {
		a := makeCtx()
		switch i {
		case 0:
			a.tag = [32]byte{}
		case 1:
			a.probeOnly = true
		case 2:
			a.ranged = false
		}
		other, e := a.newDelta(rec, 1)
		a.close()
		if e != nil || other.(*authDeltaBody).directory != nil {
			t.Fatal("unserved lookup", i, e)
		}
	}
	pc.dropTagged(map[[32]byte]struct{}{c.tag: {}}, c.agen)
	fresh := makeCtx()
	defer fresh.close()
	if fresh.directory(rec.SHA, d.directory.raw) != nil {
		t.Fatal("retained after prune")
	}
	if _, err = c.newDelta(rec, 1); err != nil {
		t.Fatal(err)
	}
	if fresh.directory(rec.SHA, d.directory.raw) != nil {
		t.Fatal("stale generation published")
	}
	if _, err = fresh.newDelta(rec, 1); err != nil {
		t.Fatal(err)
	}
	pc.purge()
	if fresh.directory(rec.SHA, d.directory.raw) != nil {
		t.Fatal("survived purge")
	}

	// A reader created with a tag already in the retirement ring
	// may finish but should leave no hint for its next opener.
	rejected := makeCtx()
	defer rejected.close()
	pc.retired = new(retireLog)
	pc.retired.note(rejected.tag)
	got, e := rejected.newDelta(rec, 1)
	mustOK(t, e)
	if got.(*authDeltaBody).directory != nil || rejected.directory(rec.SHA, d.directory.raw) != nil || pc.retired.st.refused.Load() == 0 {
		t.Fatal("retired tag admitted")
	}
}
