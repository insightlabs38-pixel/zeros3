package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"testing"
)

type shortXZ3597 struct{}

func (shortXZ3597) Write(p []byte) (int, error) { return len(p) / 2, nil }
func TestBacklogNativeCheckedXZStream3597(t *testing.T) {
	type row struct {
		Name, Path string
		Raw, Wire  int64
		RawSHA     string `json:"raw_sha"`
		Blocks     []struct{ Offset, Header, Coded int64 }
	}
	ctx := context.Background()
	var rows []row
	for _, p := range []string{"/tmp/zs-resume/studies/3559/out/result.json", "/tmp/zs-resume/studies/3576/out/producers.json"} {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		var q []row
		if e = json.Unmarshal(b, &q); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, q...)
	}
	for _, x := range rows {
		f, e := os.Open(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		q, e := DecodeXZSingleStream(ctx, f, x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, h)
		if e != nil || q.Decoded != x.Raw || q.Blocks != int64(len(x.Blocks)) || fmt.Sprintf("%x", q.SHA256) != x.RawSHA || fmt.Sprintf("%x", h.Sum(nil)) != x.RawSHA || q.MaxWindow > patchMaxDict+3+(4<<20) {
			t.Fatal(x.Name, q, e)
		}
		f.Close()
		wire, e := os.ReadFile(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4, patchMaxDict, x.RawSHA, io.Discard); e == nil {
			t.Fatal("index budget")
		}
		if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, 4096, x.RawSHA, io.Discard); e == nil {
			t.Fatal("dictionary budget")
		}
		for _, at := range []int64{0, 8, x.Wire - 12, x.Wire - 16} {
			z := bytes.Clone(wire)
			z[at] ^= 1
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(z), x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, io.Discard); e == nil {
				t.Fatal("changed stream metadata", x.Name, at)
			}
		}
		if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw+1, 4<<20, patchMaxDict, x.RawSHA, io.Discard); e == nil {
			t.Fatal("decoded size")
		}
		if x.Name == "actual-none" {
			var z bytes.Buffer
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, "", &z); e == nil || z.Len() != 0 {
				t.Fatal("unchecked stream missing expected SHA")
			}
		}
		if x.Name == "nix-dependent" {
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, fmt.Sprintf("%064x", 0), io.Discard); e == nil {
				t.Fatal("wrong expanded SHA")
			}
			if _, e = DecodeXZSingleStream(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, shortXZ3597{}); !errors.Is(e, io.ErrShortWrite) {
				t.Fatal("short sink", e)
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			var b bytes.Buffer
			if _, e = DecodeXZSingleStream(c, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, patchMaxDict, x.RawSHA, &b); e != context.Canceled || b.Len() != 0 {
				t.Fatal("cancel", e)
			}
		}
		t.Logf("actual %s blocks=%d wire=%d expanded=%d retained=%d check=%d", x.Name, q.Blocks, x.Wire, x.Raw, q.MaxWindow, q.Check)
	}
}

func walkXZStreamsReverseStock3853(ctx context.Context, r io.ReaderAt, size, want, maxIndex int64, maxStreams int, emit func(XZStreamExtent) error) error {
	if ctx == nil || r == nil || size < 32 || size%4 != 0 || want < 0 || maxIndex < 8 || maxStreams < 1 {
		return fmt.Errorf("XZ concatenated bounds")
	}
	r = xzStreamContextAt{ctx, r}
	read := func(off int64, p []byte) error {
		if off < 0 || off > size-int64(len(p)) {
			return io.ErrUnexpectedEOF
		}
		n, e := r.ReadAt(p, off)
		if n != len(p) {
			return cmp.Or(e, io.ErrUnexpectedEOF)
		}
		return e
	}
	var scratch [64 << 10]byte
	var total int64
	end := size
	count := 0
	for end > 0 {
		if e := ctx.Err(); e != nil {
			return e
		}
		before := end
		// Most members have no padding. Probe one word first and grow only
		// across actual zero padding rather than reading 64 KiB per member.
		window := int64(4)
		for end > 0 {
			n := min(end, window)
			buf := scratch[:n]
			if e := read(end-n, buf); e != nil {
				return e
			}
			at := len(buf)
			for at >= 4 && binary.LittleEndian.Uint32(buf[at-4:at]) == 0 {
				at -= 4
			}
			end -= int64(len(buf) - at)
			if at != 0 {
				break
			}
			window = min(int64(len(scratch)), window*16)
		}
		pad := before - end
		if end < 24 || count >= maxStreams {
			return fmt.Errorf("XZ stream count or trailing padding")
		}
		var f, h [12]byte
		if e := read(end-12, f[:]); e != nil {
			return e
		}
		if f[10] != 'Y' || f[11] != 'Z' || crc32.ChecksumIEEE(f[4:10]) != binary.LittleEndian.Uint32(f[:4]) || f[8] != 0 {
			return fmt.Errorf("XZ stream footer")
		}
		idxSize := (int64(binary.LittleEndian.Uint32(f[4:8])) + 1) * 4
		if idxSize < 8 || idxSize > maxIndex || idxSize > end-24 {
			return fmt.Errorf("XZ stream index budget")
		}
		idxOff := end - 12 - idxSize
		crc := crc32.NewIEEE()
		if _, e := io.Copy(crc, io.NewSectionReader(r, idxOff, idxSize-4)); e != nil {
			return e
		}
		var tail [4]byte
		if e := read(end-16, tail[:]); e != nil {
			return e
		}
		if binary.LittleEndian.Uint32(tail[:]) != crc.Sum32() {
			return fmt.Errorf("XZ stream index checksum")
		}
		br := bufio.NewReaderSize(io.NewSectionReader(r, idxOff, idxSize-4), 4096)
		if x, e := br.ReadByte(); e != nil || x != 0 {
			return fmt.Errorf("XZ index marker")
		}
		blocks, e := xzStreamVLI(br)
		if e != nil || blocks > (idxSize-5)/2 {
			return fmt.Errorf("XZ index count")
		}
		var physical, raw int64
		for i := int64(0); i < blocks; i++ {
			n, e := xzStreamVLI(br)
			if e != nil || n < 5 || n > idxOff-12-physical || n > math.MaxInt64-3 {
				return fmt.Errorf("XZ index block span")
			}
			q := (n + 3) &^ 3
			if q > idxOff-12-physical {
				return fmt.Errorf("XZ block padding span")
			}
			physical += q
			m, e := xzStreamVLI(br)
			if e != nil || m > want-total-raw {
				return fmt.Errorf("XZ declared output budget")
			}
			raw += m
		}
		extra := 0
		for {
			z, e := br.ReadByte()
			if e == io.EOF {
				break
			}
			if e != nil || z != 0 || extra >= 3 {
				return fmt.Errorf("XZ index padding")
			}
			extra++
		}
		start := idxOff - 12 - physical
		if e := read(start, h[:]); e != nil {
			return e
		}
		if !bytes.Equal(h[:6], []byte{0xfd, 0x37, 0x7a, 0x58, 0x5a, 0}) || !bytes.Equal(h[6:8], f[8:10]) || crc32.ChecksumIEEE(h[6:8]) != binary.LittleEndian.Uint32(h[8:]) {
			return fmt.Errorf("XZ stream header")
		}
		if e := emit(XZStreamExtent{Offset: start, Wire: end - start, Raw: raw, Blocks: blocks, Padding: pad, Flags: f[9]}); e != nil {
			return e
		}
		count++
		total += raw
		end = start
	}
	if total != want || count == 0 {
		return fmt.Errorf("XZ aggregate output")
	}
	return nil
}

