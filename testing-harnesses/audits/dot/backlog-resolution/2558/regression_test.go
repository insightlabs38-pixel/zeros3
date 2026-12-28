package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"hash/crc64"
	"os"
	"testing"
)

func xzVLI2558(b []byte, at *int) (uint64, error) {
	var n uint64
	for i := 0; i < 9; i++ {
		if *at >= len(b) {
			return 0, fmt.Errorf("XZ VLI extent")
		}
		c := b[*at]
		*at++
		n |= uint64(c&127) << uint(7*i)
		if c < 128 {
			if i > 0 && c == 0 {
				return 0, fmt.Errorf("XZ nonminimal VLI")
			}
			return n, nil
		}
	}
	return 0, fmt.Errorf("XZ VLI range")
}
func xzDecode2558(b []byte, want int64) ([]byte, int, error) {
	bad := func() ([]byte, int, error) { return nil, 0, fmt.Errorf("XZ checked single-stream geometry") }
	if len(b) < 24 || len(b)%4 != 0 || !bytes.Equal(b[:6], []byte{0xfd, 0x37, 0x7a, 0x58, 0x5a, 0}) || b[6] != 0 || crc32.ChecksumIEEE(b[6:8]) != binary.LittleEndian.Uint32(b[8:12]) {
		return bad()
	}
	footer := b[len(b)-12:]
	if !bytes.Equal(footer[10:], []byte("YZ")) || !bytes.Equal(footer[8:10], b[6:8]) || crc32.ChecksumIEEE(footer[4:10]) != binary.LittleEndian.Uint32(footer[:4]) {
		return bad()
	}
	var check int
	switch b[7] {
	case 0:
		check = 0
	case 1:
		check = 4
	case 4:
		check = 8
	case 10:
		check = 32
	default:
		return bad()
	}
	isize := (uint64(binary.LittleEndian.Uint32(footer[4:])) + 1) * 4
	if isize > uint64(len(b)-24) || isize < 8 {
		return bad()
	}
	iend := len(b) - 12
	istart := iend - int(isize)
	idx := b[istart:iend]
	if idx[0] != 0 || crc32.ChecksumIEEE(idx[:len(idx)-4]) != binary.LittleEndian.Uint32(idx[len(idx)-4:]) {
		return bad()
	}
	at := 1
	count, e := xzVLI2558(idx[:len(idx)-4], &at)
	if e != nil || count > uint64(len(idx)-at)/2 {
		return bad()
	}
	out := make([]byte, 0, min(int(want), 1<<20))
	pos := 12
	for j := uint64(0); j < count; j++ {
		unpadded, e := xzVLI2558(idx[:len(idx)-4], &at)
		if e != nil {
			return bad()
		}
		plain, e := xzVLI2558(idx[:len(idx)-4], &at)
		if e != nil || plain > uint64(want-int64(len(out))) || unpadded > uint64(istart-pos) {
			return bad()
		}
		if pos >= istart {
			return bad()
		}
		hs := 4 * (int(b[pos]) + 1)
		if hs < 8 || hs > istart-pos || uint64(hs+check) >= unpadded {
			return bad()
		}
		bh := b[pos : pos+hs]
		if crc32.ChecksumIEEE(bh[:len(bh)-4]) != binary.LittleEndian.Uint32(bh[len(bh)-4:]) || bh[1]&0x3f != 0 {
			return bad()
		}
		coded := int(unpadded) - hs - check
		flags := bh[1]
		bo := 2
		limit := bh[:len(bh)-4]
		if flags&0x40 != 0 {
			x, e := xzVLI2558(limit, &bo)
			if e != nil || x != uint64(coded) {
				return bad()
			}
		}
		if flags&0x80 != 0 {
			x, e := xzVLI2558(limit, &bo)
			if e != nil || x != plain {
				return bad()
			}
		}
		filter, e := xzVLI2558(limit, &bo)
		if e != nil || filter != 0x21 {
			return nil, 0, fmt.Errorf("XZ filter chain outside LZMA2 reference")
		}
		plen, e := xzVLI2558(limit, &bo)
		if e != nil || plen != 1 || bo >= len(limit) || limit[bo] > 28 {
			return bad()
		}
		bo++
		for _, x := range limit[bo:] {
			if x != 0 {
				return bad()
			}
		}
		payloadEnd := pos + hs + coded
		if coded < 1 || payloadEnd > istart || b[payloadEnd-1] != 0 {
			return bad()
		}
		padded := int((unpadded + 3) &^ 3)
		if padded > istart-pos {
			return bad()
		}
		checkAt := pos + padded - check
		for _, x := range b[payloadEnd:checkAt] {
			if x != 0 {
				return bad()
			}
		}
		// Existing native LZMA2 section decoder consumes the stream and block
		// headers but not the terminating LZMA2 zero/control or XZ checks.
		input := make([]byte, 0, 12+hs+coded-1)
		input = append(input, b[:12]...)
		input = append(input, b[pos:payloadEnd-1]...)
		var z patchXZ
		raw, e := z.decode(input, int64(plain))
		if e != nil || uint64(len(raw)) != plain {
			return nil, 0, fmt.Errorf("native XZ block LZMA2: %v", e)
		}
		ck := b[checkAt : pos+padded]
		switch check {
		case 4:
			if crc32.ChecksumIEEE(raw) != binary.LittleEndian.Uint32(ck) {
				return bad()
			}
		case 8:
			if crc64.Checksum(raw, crc64.MakeTable(crc64.ECMA)) != binary.LittleEndian.Uint64(ck) {
				return bad()
			}
		case 32:
			h := sha256.Sum256(raw)
			if !bytes.Equal(h[:], ck) {
				return bad()
			}
		}
		out = append(out, raw...)
		pos += padded
	}
	for _, x := range idx[at : len(idx)-4] {
		if x != 0 {
			return bad()
		}
	}
	if pos != istart || int64(len(out)) != want {
		return bad()
	}
	return out, int(count), nil
}
func TestBacklogNativeXZ2558(t *testing.T) {
	type fixture struct {
		Name, Path, SHA, DecodedSHA string
		Offset                      int
		Decoded                     int64
		Supported                   bool
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2558/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []fixture
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	var plain int64
	blocks, ok, opaque := 0, 0, 0
	for _, r := range rows {
		b, e := os.ReadFile(r.Path)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
			t.Fatal("producer pin", r.Name)
		}
		out, n, e := xzDecode2558(b[r.Offset:], r.Decoded)
		if !r.Supported {
			if e == nil {
				t.Fatal("unsupported filter chain accepted")
			}
			opaque++
			continue
		}
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(out)) != r.DecodedSHA {
			t.Fatalf("actual XZ %s: %v", r.Name, e)
		}
		ok++
		blocks += n
		plain += int64(len(out))
		if r.Offset == 0 {
			t.Logf("actual %s blocks=%d bytes=%d", r.Name, n, len(out))
		}
	}
	t.Logf("actual checked XZ streams=%d blocks=%d decoded=%d unsupported filter controls=%d", ok, blocks, plain, opaque)
}
