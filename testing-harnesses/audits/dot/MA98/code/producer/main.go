package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"github.com/parquet-go/parquet-go/encoding/thrift"
	"math"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func series(w thrift.Writer, t thrift.Type, i int, mixed bool) {
	switch t {
	case thrift.BOOL:
		check(w.WriteBool(i%5 == 0))
	case thrift.I8:
		check(w.WriteInt8(int8(i)))
	case thrift.I16:
		check(w.WriteInt16(int16(i%61 - 30)))
	case thrift.I32:
		n := int32(i%117 - 58)
		if mixed && i%7 == 3 {
			n = int32(i * 33017)
		}
		check(w.WriteInt32(n))
	case thrift.I64:
		n := int64(i % 7)
		if mixed && i%5 == 0 {
			n = int64(i) << 38
		}
		check(w.WriteInt64(n))
	case thrift.DOUBLE:
		check(w.WriteFloat64(math.Sin(float64(i))))
	case thrift.BINARY:
		check(w.WriteString(fmt.Sprintf("column/section-%d", i%711)))
	}
}
func main() {
	if os.Args[1] == "indexes" {
		indexes(os.Args[2], os.Args[3:])
		return
	}
	types := []thrift.Type{thrift.BOOL, thrift.I8, thrift.I16, thrift.I32, thrift.I64, thrift.DOUBLE, thrift.BINARY}
	put := func(s string, n int, b *bytes.Buffer) {
		check(os.WriteFile(filepath.Join(os.Args[1], s), b.Bytes(), 0644))
		fmt.Printf("%s\t%d\t%d\t%x\n", s, n, b.Len(), sha256.Sum256(b.Bytes()))
	}
	for _, n := range []int{0, 1, 7, 8, 14, 15, 129, 4096, 32768} {
		for _, t := range types {
			for _, mixed := range []bool{false, true} {
				if mixed && t != thrift.I32 && t != thrift.I64 {
					continue
				}
				var b bytes.Buffer
				w := (&thrift.CompactProtocol{}).NewWriter(&b)
				check(w.WriteList(thrift.List{Size: int32(n), Type: t}))
				for i := 0; i < n; i++ {
					series(w, t, i, mixed)
				}
				put(fmt.Sprintf("list-%d-%d-%t.bin", t, n, mixed), n, &b)
			}
		}
		for _, v := range [][2]thrift.Type{{thrift.I8, thrift.BOOL}, {thrift.DOUBLE, thrift.I8}, {thrift.BOOL, thrift.BOOL}, {thrift.DOUBLE, thrift.DOUBLE}, {thrift.BINARY, thrift.I64}} {
			var b bytes.Buffer
			w := (&thrift.CompactProtocol{}).NewWriter(&b)
			check(w.WriteMap(thrift.Map{Size: int32(n), Key: v[0], Value: v[1]}))
			for i := 0; i < n; i++ {
				series(w, v[0], i, true)
				series(w, v[1], i+1, true)
			}
			put(fmt.Sprintf("map-%d-%d-%d.bin", v[0], v[1], n), n, &b)
		}
	}
	for _, n := range []int{8, 129, 4096} {
		var b bytes.Buffer
		w := (&thrift.CompactProtocol{}).NewWriter(&b)
		check(w.WriteList(thrift.List{Size: int32(n), Type: thrift.STRUCT}))
		for i := 0; i < n; i++ {
			check(w.WriteField(thrift.Field{ID: 1, Type: thrift.I32}))
			check(w.WriteInt32(int32(i)))
			check(w.WriteField(thrift.Field{ID: 1, Type: thrift.TRUE}))
			check(w.WriteField(thrift.Field{ID: 21, Type: thrift.BINARY}))
			check(w.WriteString(fmt.Sprintf("field-%d", i%61)))
			check(w.WriteField(thrift.Field{Type: thrift.STOP}))
		}
		put(fmt.Sprintf("structlist-%d.bin", n), n, &b)
	}
}
