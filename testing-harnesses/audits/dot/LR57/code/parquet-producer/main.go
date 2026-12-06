package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"github.com/klauspost/compress/s2"
	parquet "github.com/parquet-go/parquet-go"
	"github.com/parquet-go/parquet-go/format"
	"math"
	"os"
	"path/filepath"
	"reflect"
)

type snappy struct{ mode string }

func (s snappy) String() string                            { return "SNAPPY" }
func (s snappy) CompressionCodec() format.CompressionCodec { return format.Snappy }
func (s snappy) Encode(dst, p []byte) ([]byte, error) {
	if s.mode == "best" {
		return s2.EncodeSnappyBest(dst[:cap(dst)], p), nil
	}
	if s.mode == "better" {
		return s2.EncodeSnappyBetter(dst[:cap(dst)], p), nil
	}
	return s2.EncodeSnappy(dst[:cap(dst)], p), nil
}
func (s snappy) Decode(dst, p []byte) ([]byte, error) { return s2.Decode(dst[:cap(dst)], p) }

type row struct {
	Distance *float64 `parquet:"distance,optional,plain"`
	Fare     float64  `parquet:"fare,plain"`
	Pressure float32  `parquet:"pressure,plain"`
	Position int64    `parquet:"position,plain"`
}

func main() {
	at := func(n string) []byte {
		x, e := os.ReadFile(filepath.Join(os.Args[1], n))
		if e != nil {
			panic(e)
		}
		return x
	}
	f := at("green25-trip_distance.f64")
	y := at("yellow24-total_amount.f64")
	a := at("P-part-1.f32")
	n := min(len(f)/8, len(y)/8, len(a)/4, 131069)
	rows := make([]row, n)
	for i := range rows {
		if i%53 != 0 {
			x := math.Float64frombits(binary.LittleEndian.Uint64(f[i*8:]))
			rows[i].Distance = &x
		}
		rows[i].Fare = math.Float64frombits(binary.LittleEndian.Uint64(y[i*8:]))
		rows[i].Pressure = math.Float32frombits(binary.LittleEndian.Uint32(a[i*4:]))
		rows[i].Position = int64(i)
	}
	for _, v := range []int{1, 2} {
		for _, m := range []string{"better", "best"} {
			for _, target := range []int{1 << 16, 1 << 18} {
				path := filepath.Join(os.Args[2], fmt.Sprintf("s2-%s-v%d-%d.parquet", m, v, target))
				if e := parquet.WriteFile(path, rows, parquet.Compression(snappy{m}), parquet.DataPageVersion(v), parquet.PageBufferSize(target), parquet.MaxRowsPerRowGroup(65537)); e != nil {
					panic(e)
				}
				x, e := parquet.ReadFile[row](path)
				if e != nil || !reflect.DeepEqual(x, rows) {
					panic(fmt.Sprintf("producer roundtrip %s: %v", path, e))
				}
				p, e := os.ReadFile(path)
				if e != nil {
					panic(e)
				}
				fmt.Printf("%s\t%d\t%d\t%x\n", filepath.Base(path), len(rows), len(p), sha256.Sum256(p))
			}
		}
	}
}
