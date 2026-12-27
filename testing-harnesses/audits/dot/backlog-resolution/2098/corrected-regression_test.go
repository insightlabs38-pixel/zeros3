package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBacklogBoundedTarNativeIntegration2098(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("actual.tar", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	must(e)
	p := "/tmp/zs-resume/studies/2088/real-reordered.tar"
	source, e := os.Open(p)
	must(e)
	buf := make([]byte, 1<<20)
	at := int64(0)
	for {
		n, e := source.Read(buf)
		if n > 0 {
			m, x := f.WriteAt(buf[:n], at)
			must(x)
			if m != n {
				t.Fatal("short input")
			}
			at += int64(n)
		}
		if e == io.EOF {
			break
		}
		must(e)
	}
	must(source.Close())
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	fix, e := os.ReadFile("/tmp/zs-resume/studies/2088/fixture.json")
	must(e)
	var expected struct {
		IDs []string `json:"ids"`
	}
	must(json.Unmarshal(fix, &expected))
	c, e := s.CorpusBuild(context.Background(), CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: "tar"})
	must(e)
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	g, e := s.cpOpen(c.Tree, c.Generation)
	must(e)
	j := 0
	must(g.walk(context.Background(), CorpusPlan{}, 0, -1, func(_ int64, r *cpRec) error {
		if j >= len(expected.IDs) || hex.EncodeToString(r.id[:]) != expected.IDs[j] {
			t.Fatal("actual independent sample identity", j)
		}
		j++
		return nil
	}))
	g.close()
	if j != len(expected.IDs) {
		t.Fatal("sample count", j)
	}
	v, e := s.CorpusVerify(context.Background(), c.Tree, c.Generation)
	must(e)
	if !v.OK {
		t.Fatal(v.Problems)
	}
	st, e := s.Verify(true)
	must(e)
	if !st.OK() {
		t.Fatal(st.Issues)
	}
	// Ordinary legitimate sparse tar from GNU tar; the streaming geometry
	// shortcut must refuse direct offset interpretation and leave fallback.
	d := t.TempDir()
	host, e := os.Create(filepath.Join(d, "sample.bin"))
	must(e)
	must(host.Truncate(8 << 20))
	_, e = host.WriteAt([]byte("legitimate sparse tail"), (8<<20)-4096)
	must(e)
	must(host.Close())
	out := filepath.Join(d, "sparse.tar")
	command := exec.Command("tar", "--sparse", "--format=pax", "-cf", out, "-C", d, "sample.bin")
	if b, e := command.CombinedOutput(); e != nil {
		t.Fatalf("GNU tar %v %s", e, b)
	}
	b, e := os.ReadFile(out)
	must(e)
	it := &cpItem{Path: "sparse.tar", Size: int64(len(b))}
	if _, e := cpIndexTarStream(it, bytes.NewReader(b), bytes.NewReader(b)); !errors.Is(e, errCPStreamSparse) {
		t.Fatalf("sparse fallback not selected %v", e)
	}
	_, e = cpIndexTar(it, bytes.NewReader(b))
	must(e)
	t.Logf("actual native reversed55 sample identities and ordinary sparse producer fallback verified")
}
