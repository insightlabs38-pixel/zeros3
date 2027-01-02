package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestScopedSpillHoldout5421(t *testing.T) {
	root := os.Getenv("ZS_ROOT5416")
	b, e := os.ReadFile(filepath.Join(root, "studies/5416/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var manifest []struct {
		Name        string
		Rows, Bytes int
		SHA256      string
	}
	if e = json.Unmarshal(b, &manifest); e != nil {
		t.Fatal(e)
	}
	if len(manifest) != 2 {
		t.Fatal("manifest")
	}
	fs := []tqField{}
	for _, name := range []string{"vendor", "pickup", "dropoff", "pu", "do", "distance_bits", "ordinal"} {
		f := tqField{Name: name, Type: TypedType{Kind: TypedInt64}}
		f.seal()
		fs = append(fs, f)
	}
	for _, p := range manifest {
		raw, e := os.ReadFile("/tmp/zs-spill5416/" + p.Name + ".bin")
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(raw)
		if len(raw) != p.Bytes || len(raw) != p.Rows*56 || hex.EncodeToString(h[:]) != p.SHA256 {
			t.Fatal("holdout identity")
		}
		rows := make([][]any, p.Rows)
		for i := range rows {
			rows[i] = make([]any, 7)
			for j := range rows[i] {
				rows[i][j] = int64(binary.LittleEndian.Uint64(raw[(i*7+j)*8:]))
			}
		}
		for _, key := range []int{1, 3, 5} {
			order := []int{key}
			for j := range fs {
				if j != key {
					order = append(order, j)
				}
			}
			want := slices.Clone(rows)
			slices.SortFunc(want, func(a, b []any) int { return cmpRow5410(a, b, order) })
			for _, budget := range []int64{1 << 20, 2 << 20, 4 << 20} {
				for _, geometry := range []int{0} {
					var high int64
					run := func(cap int64, enabled bool) (int64, bool) {
						m, e := bagMemory(context.Background(), budget, t.TempDir(), cap)
						if e != nil {
							t.Fatal(e)
						}
						if geometry != 0 && geometry != m.size {
							delta := int64(geometry - m.size)
							if delta > 0 && !m.take(delta) {
								t.Fatal("geometry scratch")
							}
							if delta < 0 {
								m.charge(delta)
							}
							m.size = geometry
							m.scratch = make([]byte, 0, geometry)
						}
						stockSize := m.size
						active := false
						if enabled {
							active = enableScoped5421(m)
						}
						if m.size != stockSize {
							t.Fatal("global page geometry changed")
						}
						x, e := bagSortBy(m, &src5410{fs: fs, rows: rows}, []bagOrder{{field: key}}, -1, 0)
						if e != nil {
							t.Fatal(e)
						}
						start := time.Now()
						got, e := collect5410(x)
						elapsed := time.Since(start)
						x.close()
						if e == nil {
							if len(got) != len(want) {
								t.Fatal("rows", len(got), len(want))
							}
							for i := range got {
								if !slices.Equal(got[i], want[i]) {
									t.Fatal("sort mismatch", p.Name, key, i)
								}
							}
						} else if !errors.Is(e, errBagSpill) && !errors.Is(e, errBagMemory) {
							t.Fatal("error", e)
						}
						if cap == 1<<30 && e != nil {
							t.Fatal("unlimited spill", e)
						}
						if m.end > cap {
							t.Fatal("physical cap")
						}
						t.Logf("file%s key%d budget%d geometry%d scoped%d cap%d enabled%t active%t result%d error%v highwater%d written%d read%d pages%d saved%d peak%d elapsedNs%d", p.Name, key, budget, m.size, capOfWriter5421(m), cap, enabled, active, len(got), e, m.end, m.written, m.read, m.fastSpillPages, m.fastSpillSaved, m.peak, elapsed.Nanoseconds())
						h := m.end
						m.close()
						if m.used != 0 {
							t.Fatal("charge cleanup", m.used)
						}
						return h, e == nil
					}
					high, _ = run(1<<30, false)
					run(1<<30, true)
					if high > 0 {
						for _, pct := range []int64{75, 85, 95} {
							cap := (high * pct / 100 / bagBlock) * bagBlock
							run(cap, false)
							run(cap, true)
						}
					}
				}
			}
		}
	}
}
