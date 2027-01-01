package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
)

func cEqual(a, b any) bool {
	switch x := a.(type) {
	case float64:
		y, ok := b.(float64)
		return ok && math.Abs(x-y) <= 1e-8+math.Abs(y)*1e-8
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i, v := range x {
			if !cEqual(v, y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			if z, ok := y[k]; !ok || !cEqual(v, z) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(a, b)
	}
}
func TestCiftiIntentActual5271(t *testing.T) {
	b, e := os.ReadFile("out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Label   string
		Intent  int32
		Shape   []int64
		Raw     string `json:"raw_sha"`
		Axes    []map[string]any
		Queries []struct {
			Lo, Hi []int64
			Raw    string `json:"raw_sha"`
		}
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, x := range rows {
		r := &niReader{src: niDisk("/tmp/zs-cifti5271-restored"), lim: niBudget{Input: 16 << 20, Decoded: 16 << 20, Output: 16 << 20, Metadata: 4 << 20, Ranges: 65536}, cached: map[string][]byte{}}
		m, e := cOpen(r, x.Label)
		if e != nil {
			t.Fatal(x.Label, e)
		}
		if m.Intent != x.Intent || fmt.Sprint(m.Shape) != fmt.Sprint(x.Shape) {
			t.Fatal("shape")
		}
		raw, e := json.Marshal(m.Axes)
		if e != nil {
			t.Fatal(e)
		}
		var axes []map[string]any
		if e = json.Unmarshal(raw, &axes); e != nil {
			t.Fatal(e)
		}
		for i, a := range axes {
			if !cEqual(a, x.Axes[i]) {
				t.Fatal("axis", x.Label, i, a, x.Axes[i])
			}
		}
		b, e := r.selection(m.Nifti, nil, nil)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x.Raw {
			t.Fatal("whole matrix", x.Label, e)
		}
		for _, q := range x.Queries {
			lo := append([]int64{0, 0, 0, 0}, q.Lo...)
			hi := append([]int64{1, 1, 1, 1}, q.Hi...)
			v, e := r.selection(m.Nifti, lo, hi)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(v)) != q.Raw {
				t.Fatal("selected matrix", x.Label, q, e)
			}
			n++
		}
		t.Logf("%s intent=%d shape=%v XML bytes=%d query count=%d axes exact", x.Label, m.Intent, m.Shape, m.XMLBytes, len(x.Queries))
	}
	if n != 192 || len(rows) != 6 {
		t.Fatal(n, len(rows))
	}
}
