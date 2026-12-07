package main

import (
	"bytes"
	"os"
	"testing"
)

func TestMA356WholeRemotePrefetch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	server := newDF22Remote(t)
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	bodies := map[string][]byte{"large": b5Text(211, 3<<20)}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5PutAll(t, s, bodies)
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	b5Repack(t, dir, repackOptions{BlockLog: 14})
	if _, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	s = df23Offload(t, dir, server, "")
	defer s.Close()
	if blocked, _ := b5BlockedLocs(s); len(blocked) == 0 {
		t.Fatal("no blocked records")
	}
	c := &remoteReadIndexes
	resident := func() int {
		c.Lock()
		defer c.Unlock()
		n := 0
		for k := range c.m {
			if b := remoteBodyAt(k.path); b != nil && b.root == dir {
				n++
			}
		}
		return n
	}
	if n := resident(); n != 0 {
		t.Fatalf("test starts with %d resident indexes", n)
	}
	body := bodies["large"]
	_, got, err := s.GetObject("b", "large")
	if err != nil || !bytes.Equal(got, body) {
		t.Fatal(err, "whole body mismatch")
	}
	n := resident()
	t.Logf("read-index entries after whole read: %d", n)
	if os.Getenv("MA356_STOCK") == "1" {
		if n == 0 {
			t.Fatal("whole-read stock did not exercise index admission")
		}
	} else if n != 0 {
		t.Fatalf("whole-object request unnecessarily admitted %d stub indexes", n)
	}
	rs, err := remoteStoreFor(s.root)
	if err != nil {
		t.Fatal(err)
	}
	before := rs.snapshot()
	off := int64(len(body)/3 + 7)
	_, _, got, err = s.GetObjectRange("b", "large", byteRange{off, off + 4095})
	if err != nil || !bytes.Equal(got, body[off:off+4096]) {
		t.Fatal(err, "span mismatch")
	}
	t.Logf("span bytes of warm remote traffic: %d", remoteStatsDelta(rs.snapshot(), before).GetBytes)
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rs, err = remoteStoreFor(s.root)
	if err != nil {
		t.Fatal(err)
	}
	before = rs.snapshot()
	_, _, got, err = s.GetObjectRange("b", "large", byteRange{off, off + 4095})
	if err != nil || !bytes.Equal(got, body[off:off+4096]) {
		t.Fatal(err, "fresh partial mismatch")
	}
	cold := remoteStatsDelta(rs.snapshot(), before).GetBytes
	if cold == 0 || resident() == 0 {
		t.Fatal("fresh partial did not take a proved stub-index path", cold, resident())
	}
	t.Logf("fresh-store span: %d backend bytes, %d indexes retained", cold, resident())
}
