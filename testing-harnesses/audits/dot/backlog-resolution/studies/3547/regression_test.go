package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

type narCompare3547 struct {
	r   io.Reader
	buf []byte
	n   int64
}

func (c *narCompare3547) Write(p []byte) (int, error) {
	if cap(c.buf) < len(p) {
		c.buf = make([]byte, len(p))
	}
	q := c.buf[:len(p)]
	n, e := io.ReadFull(c.r, q)
	if e != nil {
		return 0, e
	}
	if !bytes.Equal(p, q) {
		return 0, fmt.Errorf("canonical wire differs at %d", c.n)
	}
	c.n += int64(n)
	return n, nil
}

type narShort3547 struct{}

func (narShort3547) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}
func TestBacklogNativeNARWriter3547(t *testing.T) {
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
		tree, e := s.fileTreeNew()
		must(e)
		source := x.Source
		path := "/"
		st, e := os.Lstat(source)
		must(e)
		if !st.IsDir() {
			path = "/" + filepath.Base(source)
			source = filepath.Dir(source)
		}
		_, e = tree.SyncDir(source, "/", FileTreeSyncOptions{Checksum: true})
		must(e)
		root, e := tree.Commit()
		must(e)
		must(tree.Close())
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		p := filepath.Join(base, x.Name+".nar")
		f, e := os.Open(p)
		must(e)
		c := &narCompare3547{r: f}
		res, e := r.WriteNAR(path, c)
		must(e)
		var q [1]byte
		if n, e := f.Read(q[:]); n != 0 || e != io.EOF {
			t.Fatal("output short", x.Name, n, e)
		}
		must(f.Close())
		if c.n != x.Wire || res.Wire != x.Wire || fmt.Sprintf("%x", res.SHA256) != x.WireSHA || x.Paths > 0 && (res.Files+res.Dirs+res.Links != x.Paths || res.Logical != x.Logical) {
			t.Fatal("actual NAR result", x.Name, res)
		}
		r2, e := r.WriteNAR(path, io.Discard)
		must(e)
		if r2 != res {
			t.Fatal("repeated stream differs")
		}
		if _, e = r.WriteNAR(path, narShort3547{}); e != io.ErrShortWrite {
			t.Fatal("short sink not propagated", e)
		}
		must(r.Close())
		t.Logf("actual NAR writer %s wire=%d logical=%d files=%d dirs=%d links=%d", x.Name, res.Wire, res.Logical, res.Files, res.Dirs, res.Links)
	}
	tree, e := s.fileTreeNew()
	must(e)
	must(tree.Mknod("/fifo", fs.ModeNamedPipe, 0o644, 0))
	root, e := tree.Commit()
	must(e)
	must(tree.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	if _, e = r.WriteNAR("/", io.Discard); e == nil {
		t.Fatal("unsupported special silently omitted")
	}
	must(r.Close())
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
