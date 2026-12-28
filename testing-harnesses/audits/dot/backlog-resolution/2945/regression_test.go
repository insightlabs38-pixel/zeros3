package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

func TestBacklogTileDBGenericRaw2945(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Documented no-filter framing, with actual published Go source bytes.
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	body = body[:131073]
	var contents bytes.Buffer
	must(binary.Write(&contents, binary.LittleEndian, uint64(3)))
	for _, part := range [][]byte{body[:65536], body[65536:131072], body[131072:]} {
		must(binary.Write(&contents, binary.LittleEndian, uint32(len(part))))
		must(binary.Write(&contents, binary.LittleEndian, uint32(len(part))))
		must(binary.Write(&contents, binary.LittleEndian, uint32(0)))
		contents.Write(part)
	}
	header := make([]byte, 42)
	binary.LittleEndian.PutUint32(header[0:4], 22)
	binary.LittleEndian.PutUint64(header[4:12], uint64(contents.Len()))
	binary.LittleEndian.PutUint64(header[12:20], uint64(len(body)))
	header[20] = 4
	binary.LittleEndian.PutUint64(header[21:29], 1)
	binary.LittleEndian.PutUint32(header[30:34], 8)
	binary.LittleEndian.PutUint32(header[34:38], 65536)
	data := append(header, contents.Bytes()...)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("/raw-tile", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = f.WriteAt(data, 0)
	must(e)
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	x, e := s.FileTreeOpenTileDBGeneric(root.Tree, root.Gen, "/raw-tile", 1024)
	must(e)
	defer x.Close()
	if x.Info().Filter != 0 || x.ChunkCount() != 3 || x.Info().DecodedSize != int64(len(body)) {
		t.Fatal(x.Info())
	}
	out := make([]byte, 33)
	n, e := x.ReadDecodedAt(out, 65527, int64(len(data)), 131072)
	must(e)
	if n != len(out) || !bytes.Equal(out, body[65527:65560]) {
		t.Fatal("raw cross-frame")
	}
	all := make([]byte, len(body))
	n, e = x.ReadDecodedAt(all, 0, int64(len(data)), int64(len(body)))
	must(e)
	if n != len(body) || !bytes.Equal(all, body) {
		t.Fatal("raw full")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
