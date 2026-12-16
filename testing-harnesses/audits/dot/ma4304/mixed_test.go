package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA4304MixedTypedAndOpaque(t *testing.T) {
	root := os.Getenv("ZEROS3_MA4304_ROOT")
	const file = "duckdb-wide-mixed.parquet"
	raw, e := os.ReadFile(filepath.Join(root, "data", file))
	mustOK(t, e)
	p, e := os.ReadFile(filepath.Join(root, "fixture.json"))
	mustOK(t, e)
	var f struct {
		Size   int
		Sha256 string
	}
	mustOK(t, json.Unmarshal(p, &f))
	if len(raw) != f.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.Sha256 {
		t.Fatal("mixed fixture identity")
	}
	d, e := os.MkdirTemp(os.Getenv("ZEROS3_AUDIT_EXT4_TMP"), "mixed-typed-")
	mustOK(t, e)
	t.Cleanup(func() { mustOK(t, os.RemoveAll(d)) })
	l := &repLab{t: t, dir: d, mode: repModePrefer, want: map[string][]byte{}}
	l.open()
	t.Cleanup(l.close)
	l.s.rep.hardCodecs.Store(true)
	mustOK(t, l.s.CreateBucket("b"))
	l.put(file, raw)
	l.offline(func() {})
	l.s.SetAuthorityCache(0)
	l.s.SetWindowCache(0)
	en, _ := l.manifest(file)
	r := repMustRoot(t, l.s, en.manifestUUID)
	s := l.s.newRepSource(r.Descs, nil)
	c, e := (&repEnv{Src: s, Limits: repProdLimits}).open(r.Rep)
	mustOK(t, e)
	full, e := repSCparquetParsedRecipe(c)
	mustOK(t, e)
	end := int64(len(raw))
	footer := end - 8 - int64(binary.LittleEndian.Uint32(raw[end-8:end-4]))
	old := -1
	var a, z int64
	explicit, opaque := 0, 0
	for i, x := range full.Segs {
		if x.Kind == repPQSegData {
			old = i
			if x.Lay.LvlExpl || x.Lay.ValExpl {
				explicit++
			}
		}
		if x.Kind != repPQSegOpaque {
			continue
		}
		opaque++
		if old >= 0 && z == 0 {
			prev := full.Segs[old]
			a = prev.Off + prev.Total - min(32, prev.Total)
			if x.Off-a < 128<<10 {
				z = x.Off + int64(len(x.Hdr)) + min(64, int64(x.Page.Comp))
			}
		}
	}
	if explicit < 100 || opaque < 1 || z <= a || z > end {
		t.Fatal("not a mixed controlled workload", explicit, opaque, a, z)
	}
	only, e := repSCparquetParsedSelect(c, true, a, z)
	mustOK(t, e)
	var removed int
	for i, x := range full.Segs {
		if x.Off < z && x.Off+x.Total > a {
			continue
		}
		if len(x.Lay.LvlHdrs)+len(x.Lay.ValHdrs)+len(x.Lay.LvlPad)+len(x.Lay.ValPad) == 0 {
			continue
		}
		y := only.Segs[i]
		if len(y.Lay.LvlHdrs)+len(y.Lay.ValHdrs)+len(y.Lay.LvlPad)+len(y.Lay.ValPad) != 0 {
			t.Fatal("unselected explicit plan remained materialized")
		}
		removed++
	}
	if removed < 100 {
		t.Fatal("no scopes omitted", removed)
	}
	s.close()
	signed := gf2SignedReader(t, &authLab{t: t, s: l.s, dir: d})
	windows := [][2]int64{{a, z - a}, {a, min(4096, z-a)}, {footer, 512}, {end - 8, 8}, {max(0, a-4096), 128}}
	prior := l.s.rep.rangeReads.Load()
	for _, q := range windows {
		if !bytes.Equal(signed(file, int(q[0]), int(q[1])), raw[q[0]:q[0]+q[1]]) {
			t.Fatal("signed heterogeneous range differs", q)
		}
	}
	if l.s.rep.rangeReads.Load()-prior != int64(len(windows)) {
		t.Fatal("mixed range did not hit native combined decoder")
	}
	if !bytes.Equal(signed(file, 0, 0), raw) {
		t.Fatal("whole service control differs")
	}
	t.Logf("MA4304 mixed exact columns=%d explicit=%d skipped=%d opaque=%d signed=%d crossing_bytes=%d", len(full.Cols), explicit, removed, opaque, len(windows), z-a)
}
