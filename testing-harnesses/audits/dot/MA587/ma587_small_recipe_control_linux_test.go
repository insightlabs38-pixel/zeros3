package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMA587NoSmallRecipeAdmission(t *testing.T) {
	path := filepath.Join(os.Getenv("MA550_DATA"), "curl-paths-arrow.parquet")
	data, e := os.ReadFile(path)
	mustOK(t, e)
	l := newAuthLab(t)
	l.put("small-head", data)
	root, _, e := l.s.repConstructAt(l.man("small-head"), nil, nil, 0, true)
	mustOK(t, e)
	x := l.s.newAuthCtx()
	defer x.close()
	for i := range 6 {
		src := l.s.newRepSource(root.Descs, nil)
		call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
		mustOK(t, e)
		if call.Rep.Kind != repKindParquet || len(call.Rep.Recipe) >= 32<<10 {
			t.Fatal("small real fixture not admitted")
		}
		const n int64 = 4096
		off := int64(i*971) % (root.ObjSize - n)
		var b bytes.Buffer
		e = x.authParquetRange(call, &b, off, n)
		src.close()
		mustOK(t, e)
		if x.pqBaseSaw || x.pqBaseRecipe != nil || !bytes.Equal(data[off:off+n], b.Bytes()) {
			t.Fatal("nonadmitted head created request state or changed exact bytes")
		}
	}
}
