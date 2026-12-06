package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestMA134RegionParity(t *testing.T) {
	c := &remoteDiskCache{}
	name := remoteDiskName("fixture", "bundle", "generation")
	for _, w := range []int64{1, 7, 64, 256, 512, 1024} {
		c.regionPages = w
		for idx := int64(0); idx < 65536; idx += 31 {
			f, i := c.region(name, idx)
			want := strings.TrimSuffix(name, ".rpc") + "-r" + strconv.FormatInt(w, 36) + "-" + strconv.FormatInt(idx/w, 36) + ".rpc"
			if f != want || i != idx%w {
				t.Fatal(w, idx, f, i)
			}
		}
	}
}

var sink134 string
var offset134 int64

func BenchmarkMA134Region(b *testing.B) {
	name := remoteDiskName("fixture", "bundle", "generation")
	for _, w := range []int64{0, 64, 256} {
		c := &remoteDiskCache{regionPages: w}
		b.Run(fmt.Sprint(w), func(b *testing.B) {
			b.ReportAllocs()
			for i := range b.N {
				sink134, offset134 = c.region(name, int64(i%256000))
			}
		})
	}
}
