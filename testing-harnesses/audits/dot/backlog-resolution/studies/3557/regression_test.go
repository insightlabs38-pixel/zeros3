package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type narRoundtripCmp3557 struct {
	r   io.Reader
	buf []byte
	n   int64
}

func (c *narRoundtripCmp3557) Write(p []byte) (int, error) {
	if cap(c.buf) < len(p) {
		c.buf = make([]byte, len(p))
	}
	q := c.buf[:len(p)]
	n, e := io.ReadFull(c.r, q)
	if e != nil {
		return 0, e
	}
	if !bytes.Equal(p, q) {
		return 0, fmt.Errorf("canonical output differs at %d", c.n)
	}
	c.n += int64(n)
	return n, nil
}
func TestBacklogNativeNARRoundtrip3557(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Source         string
		Wire, Logical, Paths int64
		WireSHA              string `json:"wire_sha"`
	}
	var panel struct{ Rows []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3543/out/result.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	var extra []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/3545/out/result.json")
	must(e)
	must(json.Unmarshal(b, &extra))
	panel.Rows = append(panel.Rows, extra...)
	base := "/workspace/scratch/59970b1bf780/zs-nar3543"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, x := range panel.Rows {
		p := filepath.Join(base, x.Name+".nar")
		vr, e := s.VolumeImportFile(p, VolumeGeometry{volDefaultBlock, volDefaultFanout})
		must(e)
		st, e := os.Lstat(x.Source)
		must(e)
		name := ""
		if !st.IsDir() {
			name = "entry"
		}
		out, e := s.ProjectNAR(context.Background(), vr.Volume, vr.Gen, 0, 0, name, x.WireSHA, true)
		must(e)
		must(s.VolumeDelete(vr.Volume))
		r, e := s.FileTreeOpenReader(out.Tree, out.Generation)
		must(e)
		f, e := os.Open(p)
		must(e)
		c := &narRoundtripCmp3557{r: f}
		wire, e := r.WriteNAR(out.Path, c)
		must(e)
		var q [1]byte
		if n, e := f.Read(q[:]); n != 0 || e != io.EOF {
			t.Fatal("short canonical roundtrip", x.Name)
		}
		must(f.Close())
		must(r.Close())
		if wire.Wire != x.Wire || fmt.Sprintf("%x", wire.SHA256) != x.WireSHA || wire.Logical != out.LogicalBytes {
			t.Fatal("roundtrip receipt", x.Name, wire)
		}
		t.Logf("actual NAR %s projected and source retired; canonical re-export bytes=%d exact", x.Name, wire.Wire)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
