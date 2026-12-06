package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/klauspost/compress/s2"
	"os"
	"path/filepath"
)

func main() {
	for _, f := range []string{"yellow24-total_amount.f64", "green25-trip_distance.f64", "noaa-PRCP.f64", "TC-part-0.f32", "weights-transformer.wte.weight.f32"} {
		x, e := os.ReadFile(filepath.Join(os.Args[1], f))
		if e != nil {
			panic(e)
		}
		for _, at := range []int{0, 131076} {
			if len(x) <= at {
				continue
			}
			y := x[at:min(len(x), at+(1<<20))]
			for _, v := range []struct {
				name string
				f    func([]byte, []byte) []byte
			}{{"better", s2.EncodeSnappyBetter}, {"best", s2.EncodeSnappyBest}} {
				k := fmt.Sprintf("held-%s-%s-%d.snappy", v.name, f, at)
				p := v.f(nil, y)
				if e := os.WriteFile(filepath.Join(os.Args[2], k), p, 0644); e != nil {
					panic(e)
				}
				if d, e := s2.Decode(nil, p); e != nil || sha256.Sum256(d) != sha256.Sum256(y) {
					panic("input")
				}
				fmt.Printf("%s\t%s\t%d\t%d\t%d\t%x\t%x\n", k, f, at, len(y), len(p), sha256.Sum256(y), sha256.Sum256(p))
			}
		}
	}
}
