package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math"
	"math/bits"
)

func indexAt3271(first, step int64, k uint64) (int64, bool) {
	if step == 0 {
		return 0, false
	}
	mag := uint64(step)
	if step < 0 {
		mag = uint64(0) - mag
	}
	hi, lo := bits.Mul64(mag, k)
	if hi != 0 {
		return 0, false
	}
	if step > 0 {
		if lo > uint64(math.MaxInt64)-uint64(first) {
			return 0, false
		}
		return int64(uint64(first) + lo), true
	}
	if lo > uint64(first)-uint64(1<<63) {
		return 0, false
	}
	return int64(uint64(first) - lo), true
}
func indexPages3271(first, step, n int64) ([]byte, int, error) {
	if n <= 0 {
		return nil, 0, fmt.Errorf("index rows")
	}
	if _, ok := indexAt3271(first, step, uint64(n-1)); !ok {
		return nil, 0, fmt.Errorf("index range")
	}
	var out []byte
	pages := 0
	for at := int64(0); at < n; {
		k := min(int64(1<<20), n-at)
		v, _ := indexAt3271(first, step, uint64(at))
		body := binary.AppendUvarint(nil, 4096)
		body = binary.AppendUvarint(body, 4)
		body = binary.AppendUvarint(body, uint64(k))
		body = tcAppendInt(body, v)
		for blocks := (k - 1 + 4095) / 4096; blocks > 0; blocks-- {
			body = tcAppendInt(body, step)
			body = append(body, 0, 0, 0, 0)
		}
		dh := tcFields{{1, tcI32, k}, {2, tcI32, int64(5)}, {3, tcI32, int64(3)}, {4, tcI32, int64(3)}}
		ph := tcFields{{1, tcI32, int64(0)}, {2, tcI32, int64(len(body))}, {3, tcI32, int64(len(body))}, {4, tcI32, int64(int32(crc32.ChecksumIEEE(body)))}, {5, tcStruct, &dh}}
		out = tcAppendFields(out, &ph)
		out = append(out, body...)
		at += k
		pages++
	}
	return out, pages, nil
}
func indexFile3271(first, step, n int64) ([]byte, int, error) {
	data, k, e := indexPages3271(first, step, n)
	if e != nil {
		return nil, 0, e
	}
	name := []byte("row")
	sz := int64(len(data))
	rt := tcFields{{4, tcBinary, []byte("schema")}, {5, tcI32, int64(1)}}
	lf := tcFields{{1, tcI32, int64(2)}, {3, tcI32, int64(0)}, {4, tcBinary, name}}
	md := tcFields{{1, tcI32, int64(2)}, {2, tcListType, &tcList{t: tcI32, items: []any{int64(5), int64(3)}}}, {3, tcListType, &tcList{t: tcBinary, items: []any{name}}}, {4, tcI32, int64(0)}, {5, tcI64, n}, {6, tcI64, sz}, {7, tcI64, sz}, {9, tcI64, int64(4)}}
	c := tcFields{{2, tcI64, int64(0)}, {3, tcStruct, &md}}
	g := tcFields{{1, tcListType, tcListOf([]*tcFields{&c})}, {2, tcI64, sz}, {3, tcI64, n}, {5, tcI64, int64(4)}, {6, tcI64, sz}}
	empty := tcFields{}
	order := tcFields{{1, tcStruct, &empty}}
	f := tcFields{{1, tcI32, int64(2)}, {2, tcListType, tcListOf([]*tcFields{&rt, &lf})}, {3, tcI64, n}, {4, tcListType, tcListOf([]*tcFields{&g})}, {7, tcListType, tcListOf([]*tcFields{&order})}}
	raw := tcAppendFields(nil, &f)
	b := append([]byte("PAR1"), data...)
	b = append(b, raw...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(raw)))
	b = append(b, []byte("PAR1")...)
	return b, k, nil
}
