package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"reflect"
	"testing"
)

func TestMA863ParquetLeafIdentityAndReclaim(t *testing.T) {
	l := newAuthLab(t)
	l.s.rep.hardCodecs.Store(true)
	all := map[[32]byte]bool{}
	shared := 0
	for pass, name := range []string{"wide_plain", "wide_snappy"} {
		b, e := os.ReadFile("../data/" + name + ".parquet")
		mustOK(t, e)
		l.put(name, b)
		m := l.man(name)
		root, _, e := l.s.repConstructAt(m, nil, nil, 0, true)
		mustOK(t, e)
		d := sha256.Sum256(b)
		mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
		src := l.s.newRepSource(root.Descs, nil)
		c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
		mustOK(t, e)
		if c.Rep.Kind != repKindParquet {
			t.Fatal("not the native Parquet root")
		}
		raw, e := repSCparquetRecipe(c)
		mustOK(t, e)
		var baseline, typed [][32]byte
		mustOK(t, repPQComponents(raw, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits(),
			func(id repPQID) { baseline = append(baseline, id) }))
		mustOK(t, (repSCparquetDecoder{}).Expand(c, func(id [32]byte) { typed = append(typed, id) }))
		src.close()
		if len(typed) == 0 || !reflect.DeepEqual(baseline, typed) {
			t.Fatal("native leaf list changed")
		}
		for _, id := range typed {
			if pass == 0 {
				all[id] = true
			} else if all[id] {
				shared++
			}
		}
		t.Logf("MA863 %s leaves=%d root=%x", name, len(typed), root.Rep)
	}
	if shared == 0 {
		t.Fatal("fixture did not share retained components")
	}
	l.reclaim()
	l.verifyOK("all shared leaves verified")
	mustOK(t, l.s.DeleteObject("b", "wide_plain"))
	delete(l.want, "wide_plain")
	keep := 0
	plan, e := l.s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, e)
	mustOK(t, l.s.ApplyHistoryPrune(&plan))
	if plan.VersionsPruned != 1 {
		t.Fatalf("expected one withdrawn source, retired %d", plan.VersionsPruned)
	}
	l.reclaim()
	l.offline(func() {})
	l.verifyOK("surviving shared leaf plan")
	l.exact("survivor after liveness walk")
	want := l.want["wide_snappy"]
	if got := l.read("wide_snappy", byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
		t.Fatal("remaining shared Parquet object changed")
	}
	t.Logf("MA863 exact shared descendant-reference occurrences=%d", shared)
}
