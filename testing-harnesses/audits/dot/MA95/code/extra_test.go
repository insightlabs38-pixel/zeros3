package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func FuzzMA95CanonicalNode(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 255})
	f.Add([]byte{0})
	f.Add([]byte{255, 92, 17})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 256 {
			return
		}
		wire := binary.AppendUvarint(nil, uint64(len(b)))
		for i, v := range b {
			id := sha256.Sum256([]byte{byte(i), v})
			wire = append(wire, id[:]...)
			wire = binary.AppendUvarint(wire, uint64(v)+1)
		}
		out, e := repPQparseNode(wire, 256)
		if e != nil || len(out) != len(b) {
			t.Fatalf("canonical reliable input %v", e)
		}
		for i, x := range out {
			if x.items != uint64(b[i])+1 || x.id != sha256.Sum256([]byte{byte(i), b[i]}) {
				t.Fatal(i)
			}
		}
	})
}
func BenchmarkMA95Node(b *testing.B) {
	for _, n := range []int{1, 8, 32, 64, 128, 256} {
		es := make([]repPQentry, n)
		scratch := new(bytes.Buffer)
		var total uint64
		for i := range es {
			v := uint64(i*i%20000 + 1)
			es[i] = repPQentry{id: sha256.Sum256([]byte{byte(i), byte(n)}), items: v}
			total += v
		}
		s := repPQstreamWriter{emit: func(_ string, _ repPQID, v []byte) error { scratch.Reset(); scratch.Write(v); return nil }}
		s.ents = es
		if e := s.closeNode(); e != nil {
			b.Fatal(e)
		}
		saved := bytes.Clone(scratch.Bytes())
		b.Run(fmt.Sprintf("n%d/encode", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s.ents = es
				s.nodes = s.nodes[:0]
				if e := s.closeNode(); e != nil {
					b.Fatal(e)
				}
				ma95sink += len(s.nodes)
			}
		})
		b.Run(fmt.Sprintf("n%d/parse", n), func(b *testing.B) {
			b.ReportAllocs()
			r := repPQstreamRef{nodes: []repPQnodeRef{{sha256.Sum256(saved), total}}, total: total}
			c := repPQnewCursor(func(repPQID) ([]byte, error) { return saved, nil }, &r, repPQparseFixed(4), nil)
			for b.Loop() {
				if e := c.loadNode(0); e != nil {
					b.Fatal(e)
				}
				ma95sink += len(c.ents)
			}
		})
	}
}
func BenchmarkMA95ProductionGeometry(b *testing.B) {
	lim := repPQLimits{Hard: true}.norm()
	for _, f := range []string{"base-NONE.parquet", "base-SNAPPY.parquet"} {
		x, e := os.ReadFile(filepath.Join(os.Getenv("MA95_ASSETS"), f))
		if e != nil {
			b.Fatal(e)
		}
		o := repPQOptions{Cut: repPQCutContent, Limits: lim, Target: 4096, ColumnClasses: true}
		w, _, _, mem, _ := ma92encode(b, x, o)
		r, e := repPQParseRecipe(w, lim)
		if e != nil {
			b.Fatal(e)
		}
		get := func(id repPQID) ([]byte, error) {
			v, ok := mem[id]
			if !ok {
				return nil, io.EOF
			}
			return v, nil
		}
		chosen := -1
		for i, s := range r.Segs {
			if s.Kind == repPQSegData && s.Present > 512 && r.Cols[s.Col].Phys == repPQTDouble {
				chosen = i
			}
		}
		if chosen < 0 {
			b.Fatal(f)
		}
		off := r.Segs[chosen].Off + 11
		b.Run(f+"/range4k", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, e := repPQdecodeRange(io.Discard, r, get, off, 4096, lim); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(f+"/whole", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, e := repPQdecodeRange(io.Discard, r, get, 0, int64(len(x)), lim); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
