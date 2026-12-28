package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/adler32"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogTileDBExactZlib2955(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Path, File string
		Wire       int64
	}
	var a struct{ Tiles []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2930/out/result.json")
	must(e)
	must(json.Unmarshal(b, &a))
	var scale []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/2939/out/result.json")
	must(e)
	must(json.Unmarshal(b, &scale))
	type source struct {
		p    string
		wire int64
	}
	var sources []source
	for _, v := range a.Tiles {
		sources = append(sources, source{filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929", v.Path), v.Wire})
	}
	for _, v := range scale {
		sources = append(sources, source{filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-metascale2939/__meta", v.File), v.Wire})
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for i, v := range sources {
		b, e := os.ReadFile(v.p)
		must(e)
		if int64(len(b)) != v.wire {
			t.Fatal("exact fixture extent")
		}
		f, e := w.OpenFile(fmt.Sprintf("/tile%d", i), os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = f.WriteAt(b, 0)
		must(e)
		must(f.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for i, v := range sources {
		f, e := r.Open(fmt.Sprintf("/tile%d", i))
		must(e)
		b := make([]byte, v.wire)
		n, e := f.ReadAt(b, 0)
		if n != len(b) || e != nil && e != io.EOF {
			t.Fatal(e, n)
		}
		p := int(binary.LittleEndian.Uint32(b[30:34]))
		count := binary.LittleEndian.Uint64(b[34+p:])
		pos := 42 + p
		rebuilt := append([]byte(nil), b[:pos]...)
		var wire, decoded, blocks, tokens int
		for j := uint64(0); j < count; j++ {
			start := pos
			orig := int(binary.LittleEndian.Uint32(b[pos:]))
			size := int(binary.LittleEndian.Uint32(b[pos+4:]))
			meta := int(binary.LittleEndian.Uint32(b[pos+8:]))
			pos += 12
			m := b[pos : pos+meta]
			pos += meta
			if binary.LittleEndian.Uint32(m) != 0 || binary.LittleEndian.Uint32(m[4:]) != 1 {
				t.Fatal("actual simple compression metadata")
			}
			raw := b[pos : pos+size]
			pos += size
			if len(raw) < 6 || raw[0]&15 != 8 || (int(raw[0])*256+int(raw[1]))%31 != 0 || raw[1]&0x20 != 0 {
				t.Fatal("actual zlib header")
			}
			z, e := zlib.NewReader(bytes.NewReader(raw))
			must(e)
			external, e := io.ReadAll(z)
			must(e)
			must(z.Close())
			repDFinitFixed()
			st := &repDFStream{}
			p := repDFparser{br: repDFbitReader{data: raw[2 : len(raw)-4]}, opt: repDFOptions{MaxOutput: orig, MaxBlocks: 4096}.norm(), s: st}
			must(p.run())
			if st.Consumed != len(raw)-6 || len(st.Plain) != orig || !bytes.Equal(st.Plain, external) || adler32.Checksum(st.Plain) != binary.BigEndian.Uint32(raw[len(raw)-4:]) {
				t.Fatal("exact zlib source semantics")
			}
			def, e := st.Bytes()
			must(e)
			newZ := append(append(append([]byte(nil), raw[:2]...), def...), raw[len(raw)-4:]...)
			if !bytes.Equal(newZ, raw) {
				t.Fatal("exact original compressed frame")
			}
			rebuilt = append(rebuilt, b[start:start+12+meta]...)
			rebuilt = append(rebuilt, newZ...)
			wire += len(raw)
			decoded += orig
			blocks += len(st.Blocks)
			for _, x := range st.Blocks {
				tokens += len(x.Tokens)
			}
		}
		if pos != len(b) || !bytes.Equal(rebuilt, b) {
			t.Fatal("whole tile source")
		}
		t.Logf("%s exact tile=%x chunks=%d zlib=%d decoded=%d deflate-blocks=%d tokens=%d", filepath.Base(v.p), sha256.Sum256(rebuilt), count, wire, decoded, blocks, tokens)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
