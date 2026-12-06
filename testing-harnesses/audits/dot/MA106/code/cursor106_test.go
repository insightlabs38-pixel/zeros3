package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA106CursorExact(t *testing.T) {
	raw := bytes.Repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7}, 1<<15)
	patches := make([]repIXPatch, 0, 15000)
	for x := int64(3); x < int64(len(raw))-5; x += 16 {
		patches = append(patches, repIXPatch{Off: x, Len: uint8(1 + x%5), Bytes: [5]byte{98, 99, 103, 109, 115}})
	}
	spans := []repIXSpan{{Off: 0, Len: 112}, {Off: 52007, Len: 1573}, {Off: 202342, Len: 15}}
	for _, stop := range []int{0, 1, 7, 100, 678, 3452} {
		r0 := &ma106Reader{r: bytes.NewReader(raw), trace: sha256.New(), stop: stop}
		r1 := &ma106Reader{r: bytes.NewReader(raw), trace: sha256.New(), stop: stop}
		v0, err := repIXNewWindowView(r0, int64(len(raw)), spans, patches)
		if err != nil {
			t.Fatal(err)
		}
		v1, err := repIXNewWindowView(r1, int64(len(raw)), spans, patches)
		if err != nil {
			t.Fatal(err)
		}
		c := repDXMaskCursor{v: v1}
		var x uint64 = 1234567
		for j := 0; j < 8192; j++ {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			var off int64
			switch j % 4 {
			case 0:
				off = int64(j*16) % v0.Size()
			case 1:
				off = int64(j*16+16) % v0.Size()
			case 2:
				off = int64(x%uint64(v0.Size()+200)) - 100
			default:
				off = v0.Size() - int64(x%400)
			}
			n := int(x % 319)
			b0, b1 := bytes.Repeat([]byte{0xae}, n), bytes.Repeat([]byte{0xae}, n)
			w0, e0 := v0.ReadAt(b0, off)
			w1, e1 := c.ReadAt(b1, off)
			if w0 != w1 || !bytes.Equal(b0, b1) || fmt.Sprint(e0) != fmt.Sprint(e1) {
				t.Fatalf("stop%d j%d: original %d %v candidate %d %v", stop, j, w0, e0, w1, e1)
			}
		}
		if r0.calls != r1.calls || !bytes.Equal(r0.trace.Sum(nil), r1.trace.Sum(nil)) {
			t.Fatal("physical read changed", stop)
		}
	}
	t.Log("49,152 exact random/ordered/rewound window controls; physical traces equal")
}
