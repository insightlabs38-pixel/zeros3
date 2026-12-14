package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMA3145OwnerPricingExact(t *testing.T) {
	root := os.Getenv("MA3145_FIXTURES")
	actual, e := os.ReadFile(filepath.Join(root, "lr735/fixture/curl-8.24.0.tar.gz"))
	mustOK(t, e)
	replay := bytes.Repeat([]byte("repeated parts in a normal sparse image\n"), 256<<10)
	pending := newAuthLab(t)
	placed := newAuthLab(t)
	count := 0
	for _, v := range []struct {
		key string
		raw []byte
	}{{"ordinary", actual}, {"repeat", replay}} {
		placed.put(v.key, v.raw)
		m := placed.man(v.key)
		id, e := decodeHexSHA256(m.ObjectSHA256)
		mustOK(t, e)
		nd := &rgNode{sha: id, size: m.TotalLength, obj: &authObj{sha: id, man: m}}
		for _, l := range []*authLab{placed, pending} {
			makeGraph := func() *rgGraph {
				return &rgGraph{s: l.s, pol: OptimizePolicy{JointPlacement: true}.norm(), block: 4096, cid: map[[32]byte]int32{}}
			}
			a, b := makeGraph(), makeGraph()
			for pass := 0; pass < 2; pass++ {
				old, e := a.ma3145OwnerCDC(nd, v.raw, nil)
				mustOK(t, e)
				next, e := b.cdcOpt(nd, v.raw, nil)
				mustOK(t, e)
				if !reflect.DeepEqual(old, next) || !reflect.DeepEqual(a.cid, b.cid) ||
					!reflect.DeepEqual(a.cphys, b.cphys) || !reflect.DeepEqual(a.cpacked, b.cpacked) ||
					!reflect.DeepEqual(a.cprice, b.cprice) {
					t.Fatal("option or component accounting changed", v.key, pass)
				}
				count++
			}
		}
	}
	placed.close()
	placed.open()
	placed.exact("MA3145 existing stored bodies")
	t.Logf("MA3145 exact staged/existing CDC comparisons=%d", count)
}
