package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"testing"
)

func TestMA417IndependentCanonicalOwners(t *testing.T) {
	l := newAuthLab(t)
	data := b7Rand(417, 768<<10)
	sum := sha256.Sum256(data)
	newGraph := func() (*rgGraph, *rgNode, *os.File) {
		f, e := os.CreateTemp(t.TempDir(), "temporary-canonical")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(data); e != nil {
			t.Fatal(e)
		}
		g := &rgGraph{s: l.s, cid: map[[32]byte]int32{}, block: 4096}
		wrap := &rgNode{obj: &authObj{bucket: "b", key: "test"}}
		nd := &rgNode{sha: sum, size: int64(len(data))}
		if e = g.canonAttach(nd, wrap, &repCanon{SHA: sum, Size: int64(len(data)), File: f}); e != nil {
			t.Fatal(e)
		}
		g.nodes = append(g.nodes, nd)
		return g, nd, f
	}
	a, ad, af := newGraph()
	b, bd, bf := newGraph()
	if ad.obj.man.ManifestUUID == bd.obj.man.ManifestUUID {
		t.Fatal("planning identities not isolated")
	}
	if l.s.canon.lookup(ad.obj.man) != af || l.s.canon.lookup(bd.obj.man) != bf {
		t.Fatal("file is from the wrong planning pass")
	}
	closeA := make(chan struct{})
	go func() { a.close(); close(closeA) }()
	rd := l.s.openObjectReader(bd.obj.man, byteRange{0, int64(len(data)) - 1})
	defer rd.close()
	var all []byte
	for {
		next, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, next...)
	}
	<-closeA
	if !bytes.Equal(all, data) {
		t.Fatal("other pass teardown changed bytes")
	}
	if l.s.canon.lookup(ad.obj.man) != nil || l.s.canon.lookup(bd.obj.man) != bf {
		t.Fatal("unrelated teardown changed live source")
	}
	c := l.s.newManifestReaderAt(bd.obj.man)
	span := make([]byte, 4096)
	if _, e := c.ReadAt(span, 16<<10); e != nil || !bytes.Equal(span, data[16<<10:20<<10]) {
		t.Fatal("surviving source range differs", e)
	}
	c.close()
	b.close()
	if l.s.canon.lookup(bd.obj.man) != nil {
		t.Fatal("closed owner survived")
	}
}
