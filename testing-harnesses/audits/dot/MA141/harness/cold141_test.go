package main

import (
	"bytes"
	"fmt"
	"runtime"
	"slices"
	"testing"
)

func TestMA141ColdSplitNative(t *testing.T) {
	for _, shape := range []int{0, 1, 3, 16, 100} {
		rows := fixture141(129)
		l := &liveSet{manifests: newDigestTable(len(rows))}
		var data, meta []compactCandidate
		for i, c := range rows {
			if (i*57)%100 < shape {
				l.manifests.put(c.sum, 0)
				meta = append(meta, c)
			} else {
				data = append(data, c)
			}
		}
		a, b := splitColdCarry(rows, l)
		if len(data) == 0 || len(meta) == 0 {
			if len(b) != 0 || !slices.Equal(a, rows) || &a[0] != &rows[0] {
				t.Fatal("homogeneous group copied or changed", shape)
			}
		} else if !slices.Equal(a, data) || !slices.Equal(b, meta) || cap(a) != len(a) || cap(b) != len(b) {
			t.Fatal("native manifest partition reordered records", shape)
		}
		for _, c := range append(slices.Clone(a), b...) {
			i := int(c.sum[0])
			if i < len(rows) && !bytes.Equal(rows[i].sum[:], c.sum[:]) {
				t.Fatal("digest mismatch", i)
			}
		}
	}
}

func BenchmarkMA141ColdNative(b *testing.B) {
	rows := fixture141(131072)
	for _, p := range []int{0, 1, 50, 100} {
		l := &liveSet{manifests: newDigestTable(len(rows))}
		for i, c := range rows {
			if (i*57)%100 < p {
				l.manifests.put(c.sum, 0)
			}
		}
		for _, mode := range []string{"copy", "smart"} {
			b.Run(fmt.Sprintf("%d/%s", p, mode), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					var data, meta []compactCandidate
					if mode == "copy" {
						for _, r := range rows {
							if l.hasManifest(r.sum) {
								meta = append(meta, r)
							} else {
								data = append(data, r)
							}
						}
						if len(meta) == 0 || len(data) == 0 {
							data, meta = rows, nil
						}
					} else {
						data, meta = splitColdCarry(rows, l)
					}
					plan141Tail = data
					runtime.KeepAlive(meta)
				}
			})
		}
	}
}
