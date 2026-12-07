// Typed byte census only; does not add a codec or a format.
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLR291TypedNativeValueStreams(t *testing.T) {
	rootdir := os.Getenv("LR291_DATA")
	if rootdir == "" {
		t.Fatal("pinned typed test data required")
	}
	for _, label := range []string{"m4-training", "m4-held-out", "noaa-mlo"} {
		wanted, e := os.ReadFile(filepath.Join(rootdir, label+".f64"))
		mustOK(t, e)
		for _, enc := range []string{"none", "snappy"} {
			name := label + "-" + enc
			t.Run(name, func(t *testing.T) {
				full, e := os.ReadFile(filepath.Join(rootdir, name+".parquet"))
				mustOK(t, e)
				l := newAuthLab(t)
				l.put("real", full)
				root, _, e := l.s.repConstructAt(l.man("real"), nil, nil, 0, true)
				mustOK(t, e)
				old, e := seekRead(t, l.s, root, 0, int64(len(full)))
				mustOK(t, e)
				if !bytes.Equal(old, full) {
					t.Fatal("original full file bytes changed")
				}
				src := l.s.newRepSource(root.Descs, nil)
				defer src.close()
				c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
				mustOK(t, e)
				if c.Rep.Kind != repKindParquet {
					t.Fatalf("normal path did not admit fixture as Parquet: type %d", c.Rep.Kind)
				}
				rec, e := repSCparquetReadRecipe(c)
				mustOK(t, e)
				var buf bytes.Buffer
				var vc, nodes int
				var physicalLogical int64
				distinct := make(map[repPQID]int)
				for _, col := range rec.Cols {
					if col.Phys != repPQTDouble || col.MaxDef > 1 || !col.HasV {
						t.Fatalf("not a canonical non-null DOUBLE stream: %d/%d", col.Phys, col.MaxDef)
					}
					spec := repPQcolSpec{Phys: col.Phys, TypeLen: col.TypeLen, MaxDef: col.MaxDef}
					st := repPQRangeStats{}
					cur := repPQnewCursor(func(id repPQID) ([]byte, error) {
						b, e := c.structuredGet(id)
						if e == nil {
							distinct[id] = len(b)
						}
						return b, e
					}, &col.V, spec.valueParser(), &st)
					for {
						v, n, e := cur.next()
						if errors.Is(e, io.EOF) {
							break
						}
						mustOK(t, e)
						if n != 1 || len(v) != 8 {
							t.Fatal("nonexact physical typed record")
						}
						buf.Write(v)
						vc++
					}
					nodes += st.Nodes
					physicalLogical += st.Bytes
				}
				if !bytes.Equal(buf.Bytes(), wanted) {
					t.Fatal("canonical native physical values disagree with independent writer/raw IEEE reference")
				}
				for i := range 32 {
					n := min(int64(len(full)), 1024)
					off := int64(i*104729) % (int64(len(full)) - n + 1)
					got, _, e := repSCReadParquetRange(c, off, n)
					mustOK(t, e)
					if !bytes.Equal(got, full[off:off+n]) {
						t.Fatal("native cold/partial compressed bytes differ")
					}
				}
				uniqueB := 0
				for _, n := range distinct {
					uniqueB += n
				}
				t.Logf("LR291 name=%s parquetSHA=%x f64SHA=%x root=%x values=%d cols=%d serializedB=%d headB=%d nodes=%d streamedB=%d unique=%d uniqueB=%d", name, sha256.Sum256(full), sha256.Sum256(wanted), root.Rep, vc, len(rec.Cols), len(full), len(c.Rep.Recipe), nodes, physicalLogical, len(distinct), uniqueB)
			})
		}
	}
}
