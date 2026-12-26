package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type rowGroup1936 struct {
	begin, n      int64
	sum           [32]byte
	parts         [][]byte
	codec, values []int64
	logical       int64
}

func groups1936(b []byte) (*pqMeta, []rowGroup1936, error) {
	rd := func(off, n int64) ([]byte, error) {
		if off < 0 || n < 0 || off > int64(len(b))-n {
			return nil, io.ErrUnexpectedEOF
		}
		return b[off : off+n], nil
	}
	m, e := pqReadMeta(int64(len(b)), rd, 0)
	if e != nil {
		return nil, nil, e
	}
	if e = m.check(); e != nil {
		return nil, nil, e
	}
	var out []rowGroup1936
	var offset int64
	for _, g := range m.groups {
		h := sha256.New()
		var r rowGroup1936
		r.begin, r.n = offset, g.rows
		offset += g.rows
		var tmp [24]byte
		binary.LittleEndian.PutUint64(tmp[:8], uint64(g.rows))
		h.Write(tmp[:8])
		for _, c := range g.cols {
			p := b[c.off : c.off+c.size]
			r.parts = append(r.parts, p)
			r.codec = append(r.codec, c.codec)
			r.values = append(r.values, c.values)
			r.logical += c.size
			binary.LittleEndian.PutUint64(tmp[:8], uint64(c.size))
			binary.LittleEndian.PutUint64(tmp[8:16], uint64(c.codec))
			binary.LittleEndian.PutUint64(tmp[16:], uint64(c.values))
			h.Write(tmp[:])
			h.Write(p)
		}
		h.Sum(r.sum[:0])
		out = append(out, r)
	}
	return m, out, nil
}
func sameGroup1936(a, b rowGroup1936) bool {
	if a.n != b.n || a.sum != b.sum || len(a.parts) != len(b.parts) {
		return false
	}
	for i, p := range a.parts {
		if a.codec[i] != b.codec[i] || a.values[i] != b.values[i] || !bytes.Equal(p, b.parts[i]) {
			return false
		}
	}
	return true
}
func TestBacklogReferenceRowGroupDelta1936(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1936/data"
	out := filepath.Join(dir, "output")
	if e := os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	x, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fixtures []struct {
		Name      string
		OldSHA256 string `json:"old_sha256"`
		NewSHA256 string `json:"new_sha256"`
		OldBytes  int    `json:"old_bytes"`
		NewBytes  int    `json:"new_bytes"`
	}
	if e = json.Unmarshal(x, &fixtures); e != nil {
		t.Fatal(e)
	}
	if len(fixtures) != 4 {
		t.Fatal("fixture roster")
	}
	for _, f := range fixtures {
		t.Run(f.Name, func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(dir, f.Name+"-old.parquet"))
			if e != nil || len(a) != f.OldBytes || fmt.Sprintf("%x", sha256.Sum256(a)) != f.OldSHA256 {
				t.Fatal("old identity")
			}
			b, e := os.ReadFile(filepath.Join(dir, f.Name+"-new.parquet"))
			if e != nil || len(b) != f.NewBytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.NewSHA256 {
				t.Fatal("new identity")
			}
			am, ag, e := groups1936(a)
			if e != nil {
				t.Fatal(e)
			}
			bm, bg, e := groups1936(b)
			if e != nil {
				t.Fatal(e)
			}
			if len(am.schema) != len(bm.schema) {
				t.Fatal("schema mismatch")
			}
			for i, v := range am.schema {
				if !bytes.Equal(tcAppendFields(nil, v), tcAppendFields(nil, bm.schema[i])) {
					t.Fatal("exact schema mismatch")
				}
			}
			// No conversion or row identity claim across schema evolution.
			index := map[[32]byte][]int{}
			for i, g := range bg {
				index[g.sum] = append(index[g.sum], i)
			}
			seen := map[int]bool{}
			var matched [][2]int
			var deletes [][2]int64
			var inserts []int
			for i, g := range ag {
				found := -1
				for _, j := range index[g.sum] {
					if !seen[j] && sameGroup1936(g, bg[j]) {
						found = j
						break
					}
				}
				if found >= 0 {
					seen[found] = true
					matched = append(matched, [2]int{i, found})
				} else {
					deletes = append(deletes, [2]int64{g.begin, g.n})
				}
			}
			inserts = make([]int, 0)
			for j := range bg {
				if !seen[j] {
					inserts = append(inserts, j)
				}
			}
			rd := func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b))-n {
					return nil, io.ErrUnexpectedEOF
				}
				return b[off : off+n], nil
			}
			rs, total, e := pqProject(int64(len(b)), rd, nil, inserts)
			if e != nil {
				t.Fatal(e)
			}
			var projection []byte
			var shared, literal int64
			for _, r := range rs {
				if r.Source == nil {
					projection = append(projection, r.Data...)
					literal += int64(len(r.Data))
					continue
				}
				if *r.Source != 0 || r.Length == nil {
					t.Fatal("source geometry")
				}
				p, e := rd(r.Offset, *r.Length)
				if e != nil {
					t.Fatal(e)
				}
				projection = append(projection, p...)
				shared += *r.Length
			}
			if int64(len(projection)) != total || shared+literal != total {
				t.Fatal("projection geometry")
			}
			z, e := os.Create(filepath.Join(out, f.Name+"-new-groups.parquet"))
			if e != nil {
				t.Fatal(e)
			}
			_, e = z.Write(projection)
			ce := z.Close()
			if e != nil || ce != nil {
				t.Fatal(e, ce)
			}
			result := struct {
				Matched                [][2]int
				Deletes                [][2]int64
				Inserts                []int
				Shared, Literal, Total int64
				OldSHA, NewSHA         string
			}{matched, deletes, inserts, shared, literal, total, f.OldSHA256, f.NewSHA256}
			receipt, e := json.MarshalIndent(result, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, f.Name+".json"), receipt, 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("case=%s old_groups=%d new_groups=%d matched=%d old_delete_ranges=%d new_groups_added=%d projection=%d shared=%d literal=%d", f.Name, len(ag), len(bg), len(matched), len(deletes), len(inserts), total, shared, literal)
		})
	}
}
