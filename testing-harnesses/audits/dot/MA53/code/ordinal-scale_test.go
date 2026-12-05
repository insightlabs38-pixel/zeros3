package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

type ma53ScaleBody struct {
	sum  [32]byte
	keys [][32]byte
}

func ma53ScaleData(bodies, fanout int) []ma53ScaleBody {
	data := make([]ma53ScaleBody, bodies)
	var seed [8]byte
	for i := range data {
		binary.LittleEndian.PutUint64(seed[:], uint64(i)+(1<<62))
		data[i].sum = sha256.Sum256(seed[:])
		data[i].keys = make([][32]byte, fanout)
		for j := range data[i].keys {
			logical := i*fanout + j
			if i%3 == 2 && j%9 == 8 {
				logical -= fanout
			}
			binary.LittleEndian.PutUint64(seed[:], uint64(logical))
			data[i].keys[j] = sha256.Sum256(seed[:])
		}
	}
	return data
}
func ma53ScaleStock(data []ma53ScaleBody) map[[32]byte]authVLoc {
	x := make(map[[32]byte]authVLoc)
	for _, m := range data {
		for j, k := range m.keys {
			if _, dup := x[k]; !dup {
				x[k] = authVLoc{m.sum, int64(j) * 65536, 65536}
			}
		}
	}
	return x
}
func ma53ScaleOrdinal(data []ma53ScaleBody) *authVIndex {
	x := &authVIndex{byChunk: make(map[[32]byte]authVSlot)}
	for _, m := range data {
		body := -1
		for j, k := range m.keys {
			if _, dup := x.byChunk[k]; !dup {
				if body == -1 {
					body = len(x.bodies)
					x.bodies = append(x.bodies, m.sum)
				}
				x.byChunk[k] = authVSlot{body, int64(j) * 65536, 65536}
			}
		}
	}
	return x
}
func TestMA53ScaleExact(t *testing.T) {
	for _, fanout := range []int{1, 8, 32} {
		d := ma53ScaleData((1<<17)/fanout, fanout)
		s, o := ma53ScaleStock(d), ma53ScaleOrdinal(d)
		if len(s) != len(o.byChunk) {
			t.Fatal("index length changed")
		}
		for k, w := range s {
			if v, ok := o.find(k); !ok || w != v {
				t.Fatalf("changed location %x", k[:5])
			}
		}
		t.Logf("MA53ORDINAL entries=%d bodies=%d fanout=%d", len(s), len(o.bodies), fanout)
	}
}

var scaleStock map[[32]byte]authVLoc
var scaleOrdinal *authVIndex

func BenchmarkMA53Scale(b *testing.B) {
	for _, fanout := range []int{1, 8, 32} {
		d := ma53ScaleData((1<<17)/fanout, fanout)
		for _, m := range []string{"stock", "ordinal"} {
			b.Run(fmt.Sprintf("%s/F%d", m, fanout), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if m == "stock" {
						scaleStock = ma53ScaleStock(d)
					} else {
						scaleOrdinal = ma53ScaleOrdinal(d)
					}
				}
			})
		}
	}
}
