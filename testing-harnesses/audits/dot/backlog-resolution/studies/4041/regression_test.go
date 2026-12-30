package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeORCCalendar4041(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rec struct {
		Files []struct {
			File, SHA                   string
			Bytes                       int64
			Rows, Calendar, Compression uint64
			Types                       int
			Stripes                     []struct {
				Offset, Index, Data, Footer int64
				Rows                        uint64
				Streams                     [][]json.RawMessage
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4041/out/witness.json")
	must(e)
	must(json.Unmarshal(raw, &rec))
	if len(rec.Files) != 3 {
		t.Fatal("actual Java producer files")
	}
	for i := range rec.Files {
		rec.Files[i].File = "legacy/" + rec.Files[i].File
	}
	latest := rec
	latest.Files = nil
	raw, e = os.ReadFile("/tmp/zs-resume/studies/4046/out/witness.json")
	must(e)
	must(json.Unmarshal(raw, &latest))
	if len(latest.Files) != 3 {
		t.Fatal("current Java producer files")
	}
	for i := range latest.Files {
		latest.Files[i].File = "latest/" + latest.Files[i].File
	}
	rec.Files = append(rec.Files, latest.Files...)

	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, v := range rec.Files {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4041_INPUT"), v.File))
		must(e)
		if int64(len(b)) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA {
			t.Fatal("source identity")
		}
		op := FileTreeOp{Op: "put", Path: "/" + strings.ReplaceAll(v.File, "/", "-"), Data: b}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	for _, v := range rec.Files {
		f, e := rd.Open("/" + strings.ReplaceAll(v.File, "/", "-"))
		must(e)
		got, e := ReadORCPhysicalDirectory(context.Background(), f, v.Bytes, 4<<20, 100000)
		must(e)
		if got.Calendar != v.Calendar || got.Calendar == 0 || got.Rows != v.Rows || got.Compression != v.Compression || got.Types != v.Types || len(got.Stripes) != len(v.Stripes) {
			t.Fatal("actual calendar directory")
		}
		for i, st := range v.Stripes {
			g := got.Stripes[i]
			if g.Offset != st.Offset || g.IndexBytes != st.Index || g.DataBytes != st.Data || g.FooterBytes != st.Footer || g.Rows != st.Rows || len(g.Streams) != len(st.Streams) {
				t.Fatal("stripe geometry")
			}
			for j, q := range st.Streams {
				var values [4]uint64
				for k := range 4 {
					must(json.Unmarshal(q[k], &values[k]))
				}
				x := g.Streams[j]
				if x.Kind != values[0] || x.Column != values[1] || uint64(x.Offset) != values[2] || uint64(x.Length) != values[3] {
					t.Fatal("stream geometry")
				}
			}
		}
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4041_INPUT"), v.File))
		must(e)
		psn := int(b[len(b)-1])
		if psn+2 > 255 {
			t.Fatal("fixture bounds")
		}
		psStart := len(b) - 1 - psn
		var ps []byte
		must(pbEach(b[psStart:len(b)-1], func(p pbField) error {
			if p.num != 7 {
				ps = append(ps, p.raw...)
			}
			return nil
		}))
		ps = binary.AppendUvarint(ps, 7<<3)
		ps = binary.AppendUvarint(ps, 1)
		bad := append(append([]byte(nil), b[:psStart]...), ps...)
		bad = append(bad, byte(len(ps)))
		if _, e := ReadORCPhysicalDirectory(context.Background(), bytes.NewReader(bad), int64(len(bad)), 4<<20, 100000); e == nil {
			t.Fatal("unsupported separate stripe statistics")
		}
		t.Logf("actual modern Java %s calendar=%d rows=%d metadataRead=%d", v.File, got.Calendar, got.Rows, got.MetadataRead)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
