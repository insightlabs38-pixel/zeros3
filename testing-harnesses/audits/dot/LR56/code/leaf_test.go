package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type lr56Entry struct {
	D string
	N uint64
	B int
}
type lr56Node struct {
	D string
	N uint64
	B int
	A int
}
type lr56Row struct {
	F, C, S           string
	T, Cut, RootBytes int
	A                 []lr56Entry
	V                 []lr56Node
}

func TestLR56Export(t *testing.T) {
	files := []struct{ env, file string }{
		{"MA95_ASSETS", "base-NONE.parquet"}, {"MA95_ASSETS", "edit-NONE.parquet"}, {"MA95_ASSETS", "base-SNAPPY.parquet"}, {"MA95_ASSETS", "edit-SNAPPY.parquet"},
		{"LR52_ASSETS", "arrow-256w-256rg-1idx-snappy.parquet"}, {"LR52_ASSETS", "nyc-green-2025-01.parquet"}, {"MA93_ASSETS", "arrow-32x4097-64page-snappy.parquet"},
		{"MA92_ASSETS", "bss-2.0-LZ4.parquet"}, {"MA92_ASSETS", "dict-2.0-SNAPPY.parquet"},
		{"LR56_EDIT_ASSETS", "insert-SNAPPY.parquet"}, {"LR56_EDIT_ASSETS", "delete-SNAPPY.parquet"}, {"LR56_EDIT_ASSETS", "append-SNAPPY.parquet"},
	}
	for _, f := range files {
		if key := os.Getenv("LR56_FILTER"); key != "" && key != f.env {
			continue
		}
		src, e := os.ReadFile(filepath.Join(os.Getenv(f.env), f.file))
		if e != nil {
			t.Fatal(e)
		}
		for _, aim := range []int{512, 4096} {
			lim := repPQLimits{Hard: true}.norm()
			mem := map[repPQID][]byte{}
			opts := repPQOptions{ColumnClasses: true, Cut: repPQCutContent, Target: aim, Limits: lim}
			wire, _, _, e := repPQEncode(bytes.NewReader(src), int64(len(src)), opts, func(_ string, id repPQID, b []byte) error {
				if id != sha256.Sum256(b) {
					t.Fatal("digest")
				}
				if _, had := mem[id]; !had {
					mem[id] = bytes.Clone(b)
				}
				return nil
			})
			if e != nil {
				t.Fatal(f, aim, e)
			}
			recipe, e := repPQParseRecipe(wire, lim)
			if e != nil {
				t.Fatal(e)
			}
			var reconstructed bytes.Buffer
			get := func(k repPQID) ([]byte, error) {
				b, ok := mem[k]
				if !ok {
					return nil, io.EOF
				}
				return b, nil
			}
			if _, e := repPQdecodeRange(&reconstructed, recipe, get, 0, int64(len(src)), lim); e != nil || !bytes.Equal(src, reconstructed.Bytes()) {
				t.Fatal(f, aim, "exact native object", e)
			}
			q, e := os.Create(filepath.Join(os.Getenv("LR56_OUT"), fmt.Sprintf("%s-t%d.jsonl", f.file, aim)))
			if e != nil {
				t.Fatal(e)
			}
			jsonlines := json.NewEncoder(q)
			entries, rows := 0, 0
			hs := sha256.New()
			for ci, c := range recipe.Cols {
				for _, pair := range []struct {
					r   repPQstreamRef
					tag string
				}{{c.V, "value"}, {c.L, "level"}} {
					if len(pair.r.nodes) == 0 {
						continue
					}
					r := lr56Row{F: f.file, C: fmt.Sprintf("%d:%d:%d:%d", ci, c.Phys, c.TypeLen, c.MaxDef), S: pair.tag, T: aim, Cut: int(opts.Cut), RootBytes: len(wire)}
					var sum uint64
					for _, nr := range pair.r.nodes {
						b, e := get(nr.id)
						if e != nil || sha256.Sum256(b) != nr.id {
							t.Fatal("node bytes", e)
						}
						pos, e := repPQparseNode(b, repPQnodeMax*4)
						if e != nil {
							t.Fatal(e)
						}
						r.V = append(r.V, lr56Node{D: hex.EncodeToString(nr.id[:]), N: nr.items, B: len(b), A: len(pos)})
						var local uint64
						for _, entry := range pos {
							b, e := get(entry.id)
							if e != nil || sha256.Sum256(b) != entry.id {
								t.Fatal("leaf bytes", e)
							}
							if entry.items == 0 {
								t.Fatal("zero leaf")
							}
							r.A = append(r.A, lr56Entry{hex.EncodeToString(entry.id[:]), entry.items, len(b)})
							local += entry.items
						}
						if local != nr.items {
							t.Fatal("node total", f, ci, local, nr.items)
						}
						sum += local
					}
					if sum != pair.r.total {
						t.Fatal("stream total", f, ci, sum, pair.r.total)
					}
					if e = jsonlines.Encode(r); e != nil {
						t.Fatal(e)
					}
					for _, x := range r.A {
						fmt.Fprintf(hs, "%s/%d/%d;", x.D, x.N, x.B)
					}
					entries += len(r.A)
					rows++
				}
			}
			if e = q.Close(); e != nil {
				t.Fatal(e)
			}
			fmt.Printf("export\t%s\t%d\t%d\t%d\t%d\t%x\t%x\n", f.file, aim, len(src), rows, entries, sha256.Sum256(src), hs.Sum(nil))
		}
	}
}
