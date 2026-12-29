package main

import (
	"encoding/json"
	"hash/crc32"
	"os"
	"testing"
	"time"
)

func TestRepeatedCRC3538(t *testing.T) {
	type row struct {
		Prefix   uint32 `json:"prefix_crc"`
		Pattern  [4]byte
		Count    uint64
		Expected uint32
	}
	var rows []row
	b, e := os.ReadFile("out/rows.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for i, r := range rows {
		if n := crcRepeat3538(r.Prefix, r.Pattern, r.Count); n != r.Expected {
			t.Fatal(i, n, r.Expected)
		}
	}
	var p = [4]byte{0x12, 0x34, 0x56, 0x78}
	buf := make([]byte, 1<<20)
	for i := range buf {
		buf[i] = p[i&3]
	}
	var direct, fast []time.Duration
	for i := 0; i < 9; i++ {
		s := time.Now()
		n := uint32(0)
		for j := 0; j < 64; j++ {
			n = crc32.Update(n, crc32.IEEETable, buf)
		}
		direct = append(direct, time.Since(s))
		s = time.Now()
		v := crcRepeat3538(0, p, 1<<24)
		fast = append(fast, time.Since(s))
		if n != v {
			t.Fatal(n, v)
		}
	}
	t.Logf("external zlib oracle rows=%d actual 64MiB CRC direct=%v logarithmic=%v", len(rows), direct, fast)
}
