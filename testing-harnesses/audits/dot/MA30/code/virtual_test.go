package main

import (
	"bytes"
	"crypto/sha256"
	"sort"
	"testing"
)

func TestMA30VirtualBorrowAcrossReaderReuse(t *testing.T) {
	s, m, _ := ma30Store(t, ma30Cases[len(ma30Cases)-1])
	root, e := s.loadRepRoot(m.ManifestUUID)
	if e != nil {
		t.Fatal(e)
	}
	st := s.packSnap()
	for id, d := range root.Descs {
		if len(d.Refs) < 3 {
			continue
		}
		first, ok := packPrimary(s, st, nil, d.Refs[0].SHA, int64(d.Refs[0].Len))
		if !ok {
			continue
		}
		if d.Refs[0].Len < 8192 {
			continue
		}
		var rows []repPrefetchEnt
		for sum, l := range st.primaries() {
			if l.pack == first.pack && *sum != d.Refs[0].SHA {
				rows = append(rows, repPrefetchEnt{*sum, l})
			}
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].loc.off < rows[j].loc.off })
		var run []repPrefetchEnt
		for i := 1; i < len(rows); i++ {
			p, q := rows[i-1].loc, rows[i].loc
			if int64(p.off)+int64(p.stored) == int64(q.off)-packRecordHeaderSize {
				run = rows[i-1 : i+1]
				break
			}
		}
		if len(run) != 2 {
			continue
		}
		var expected []byte
		for _, r := range d.Refs {
			p, e := s.casRead(r.SHA)
			if e != nil || len(p) != int(r.Len) {
				t.Fatal(e)
			}
			expected = append(expected, p...)
		}
		if int64(len(expected)) != d.Size || sha256.Sum256(expected) != id {
			t.Fatal("expected authentic virtual descriptor")
		}
		src := s.newRepSource(root.Descs, nil)
		defer src.close()
		get := func(off int64) {
			b := make([]byte, 4096)
			n, e := src.ReadAt(id, b, off)
			if e != nil || n != len(b) || !bytes.Equal(b, expected[off:off+4096]) {
				t.Fatal(off, n, e)
			}
		}
		for k := 0; k < 11; k++ {
			src.refresh()
			get(23)
			get(23)
			src.prefetchEnts(append([]repPrefetchEnt(nil), run...))
			get(160)
			get(int64(d.Refs[0].Len) - 97)
			get(23)
			v := d.Refs[0]
			b := make([]byte, 113)
			n, e := src.ReadAt(v.SHA, b, 31)
			if e != nil || n != len(b) || !bytes.Equal(expected[31:144], b) {
				t.Fatal("direct alias transition", e)
			}
		}
		t.Log("11 normal same-pack virtual reuse, refresh and direct-transition cycles")
		return
	}
	t.Fatal("fixture contains no checked contiguous descendant run")
}
