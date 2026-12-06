package main

import (
	"crypto/sha256"
	"io"
	"testing"
)

func TestMA187RepeatedChunksAndCancellation(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("read"); e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 24<<20)
	prev := directPackMinBytes
	directPackMinBytes = 1 << 60
	_, e = s.PutObject("read", "zero", b, "application/octet-stream", nil)
	directPackMinBytes = prev
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = compactStore(dir, compactOptions{TargetBytes: 16 << 20, MinBytes: 64 << 10, Compress: true, Layout: layoutLocality}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	h, e := s.objFind("read", "zero")
	if e != nil || h == nil {
		t.Fatal(e)
	}
	sm, e := s.loadServedManifest(h.manifestUUID, h.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	rng := byteRange{start: 127, end: int64(len(b)) - 61}
	want := sha256.Sum256(b[rng.start : rng.end+1])
	for _, cancel := range []bool{false, true} {
		s.pipeStreams.Add(1)
		r := s.newPipeReader(sm, rng)
		r.fill()
		if len(r.queue) == 0 || r.queue[0].n < 2 || !r.queue[0].repeat || len(r.queue[0].sums) != 1 || r.queue[0].bytes != sm.length(0) {
			r.close()
			t.Fatal("not a repeated native read")
		}
		if cancel {
			r.close()
			if r.inflight != 0 || s.pipeStreams.Load() != 0 {
				t.Fatal("canceled stream did not release")
			}
			continue
		}
		hash := sha256.New()
		out := int64(0)
		for {
			p, e := r.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				r.close()
				t.Fatal(e)
			}
			hash.Write(p)
			out += int64(len(p))
		}
		r.close()
		var got [32]byte
		hash.Sum(got[:0])
		if out != rng.end-rng.start+1 || got != want || r.inflight != 0 || s.pipeStreams.Load() != 0 {
			t.Fatal("repeated range bytes or lifetime changed")
		}
	}

	missing, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer missing.Close()
	missing.pipeStreams.Add(1)
	r := missing.newPipeReader(sm, rng)
	data, e := r.next()
	r.close()
	if e == nil || len(data) != 0 || missing.pipeStreams.Load() != 0 {
		t.Fatal("missing repeated chunk synthesized output", e)
	}
}
