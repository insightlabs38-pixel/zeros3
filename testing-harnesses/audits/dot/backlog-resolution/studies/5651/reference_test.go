package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func key5651(t RDFTerm) string { return string(t.Kind) + t.String() }
func write5651(w io.Writer, s string) error {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(len(s)))
	if _, e := w.Write(b[:]); e != nil {
		return e
	}
	_, e := io.WriteString(w, s)
	return e
}
func read5651(r io.Reader) (string, error) {
	var b [4]byte
	if _, e := io.ReadFull(r, b[:]); e != nil {
		return "", e
	}
	n := binary.BigEndian.Uint32(b[:])
	if n == 0 || n > 1<<24 {
		return "", fmt.Errorf("term length")
	}
	v := make([]byte, n)
	_, e := io.ReadFull(r, v)
	return string(v), e
}
func hash5651(t *testing.T, p string) [32]byte {
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		t.Fatal(e)
	}
	var a [32]byte
	copy(a[:], h.Sum(nil))
	return a
}

type edge5651 struct {
	a, b uint64
	typ  uint32
}

func TestRDFSortPlan5651(t *testing.T) {
	src := os.Getenv("ZS_RDF5651_SOURCE")
	bin := os.Getenv("ZS_RDF5651_SORTER")
	in, e := os.Open(src)
	if e != nil {
		t.Fatal(e)
	}
	rd, e := NewRDFReader(in, "nquads")
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	spool := filepath.Join(dir, "role-terms.bin")
	f, e := os.Create(spool)
	if e != nil {
		t.Fatal(e)
	}
	w := bufio.NewWriterSize(f, 1<<20)
	n := 0
	for {
		q, ok, e := rd.Next()
		if e != nil {
			t.Fatal(e)
		}
		if !ok {
			break
		}
		if q.G.Kind != 0 {
			t.Fatal("actual WordNet triple source")
		}
		for _, v := range []RDFTerm{q.S, q.O} {
			if e = write5651(w, key5651(v)); e != nil {
				t.Fatal(e)
			}
		}
		n++
	}
	if e = w.Flush(); e != nil {
		t.Fatal(e)
	}
	f.Close()
	in.Close()
	if n != 118337 {
		t.Fatal("actual rows", n)
	}
	var keys, ids [32]byte
	var resultDir string
	for i, b := range []string{"8388608", "33554432"} {
		d := filepath.Join(dir, fmt.Sprint(i))
		if e = os.Mkdir(d, 0700); e != nil {
			t.Fatal(e)
		}
		c := exec.Command(bin, spool, d, b)
		out, e := c.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(out))
		}
		t.Logf("%s", out)
		k, h := hash5651(t, filepath.Join(d, "enc-keys")), hash5651(t, filepath.Join(d, "enc-ids"))
		if i == 0 {
			keys, ids, resultDir = k, h, d
		} else if k != keys || h != ids {
			t.Fatal("external first encounter output mismatch")
		}
		for _, name := range []string{"lex-ids"} {
			if e = os.Remove(filepath.Join(d, name)); e != nil {
				t.Fatal(e)
			}
		}
	}
	s, e := OpenStore(filepath.Join(dir, "store"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.RDFCreate("actual WordNet first encounter contract")
	if e != nil {
		t.Fatal(e)
	}
	g, e := s.GraphOpen(root.ID, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	start := g.st.next
	g.Close()
	in, e = os.Open(src)
	if e != nil {
		t.Fatal(e)
	}
	res, e := s.RDFLoad(t.Context(), root.ID, in, RDFLoadOptions{Expect: root.Gen, Memory: 96 << 20})
	in.Close()
	if e != nil || !res.Committed {
		t.Fatal("native RDF", e)
	}
	root = res.Root
	g, e = s.GraphOpen(root.ID, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	kf, e := os.Open(filepath.Join(resultDir, "enc-keys"))
	if e != nil {
		t.Fatal(e)
	}
	kr := bufio.NewReaderSize(kf, 1<<20)
	var count uint64
	e = g.Vertices(GraphScan{}, func(v *GraphVertex) error {
		k, e := read5651(kr)
		if e != nil {
			return e
		}
		if v.ID != start[0]+count {
			return fmt.Errorf("vertex order")
		}
		count++
		t, role, e := rdfTermOf(v)
		if e != nil {
			return e
		}
		if len(k) == 0 || byte(k[0]) != t.Kind {
			return fmt.Errorf("role")
		}
		if t.Kind == rdfBlank {
			if role != rdfIsBlank || v.Key != "" {
				return fmt.Errorf("blank key")
			}
			return nil
		}
		if k != key5651(t) {
			return fmt.Errorf("key identity")
		}
		return nil
	})
	if e != nil {
		t.Fatal("native vertices", e)
	}
	if _, e = kr.Peek(1); e != io.EOF {
		t.Fatal("unused dictionary row", e)
	}
	kf.Close()
	readIDs, e := os.Open(filepath.Join(resultDir, "enc-ids"))
	if e != nil {
		t.Fatal(e)
	}
	idReader := bufio.NewReaderSize(readIDs, 1<<20)
	id := func() uint64 {
		var b [8]byte
		if _, e := io.ReadFull(idReader, b[:]); e != nil {
			t.Fatal(e)
		}
		v := binary.BigEndian.Uint64(b[:])
		if v == 0 || v > count {
			t.Fatal("id bound")
		}
		return start[0] + v - 1
	}
	in, e = os.Open(src)
	if e != nil {
		t.Fatal(e)
	}
	rd, e = NewRDFReader(in, "nquads")
	if e != nil {
		t.Fatal(e)
	}
	wanted := map[edge5651]uint64{}
	pred := map[string]uint32{}
	n = 0
	for {
		q, ok, e := rd.Next()
		if e != nil {
			t.Fatal(e)
		}
		if !ok {
			break
		}
		a, b := id(), id()
		ty, ok := pred[q.P.Value]
		if !ok {
			ty = uint32(len(pred) + 1)
			pred[q.P.Value] = ty
		}
		x := edge5651{a, b, ty}
		if _, ok := wanted[x]; !ok {
			wanted[x] = start[1] + uint64(n)
		}
		n++
	}
	in.Close()
	if _, e = idReader.Peek(1); e != io.EOF {
		t.Fatal("unused ordinal IDs", e)
	}
	readIDs.Close()
	got := 0
	if e = g.Edges(GraphScan{}, func(v *GraphEdge) error {
		x := edge5651{v.From, v.To, v.Type}
		id, ok := wanted[x]
		if !ok || v.ID != id || len(v.Values) != 1 || v.Values[0].State == TypedPresent || pred[g.def.Types[v.Type-1].Name] != v.Type {
			return fmt.Errorf("edge identity")
		}
		got++
		return nil
	}); e != nil || got != len(wanted) {
		t.Fatal("native edges", e, got, len(wanted))
	}
	ch, e := s.GraphCheck(root.ID, root.Gen)
	if e != nil || ch.Edges != uint64(got) || res.Inserted != int64(got) || res.Terms != int64(count) {
		t.Fatal("whole proof/counts", e, res, ch)
	}
	t.Logf("actual producer rows%d exact numeric terms%d edges%d predicateTypes%d dictionarySHA%x occurrenceSHA%x exact", n, count, got, len(pred), keys, ids)
}
