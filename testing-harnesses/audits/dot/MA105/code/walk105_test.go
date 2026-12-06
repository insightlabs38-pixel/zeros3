package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Record the ordinary ReaderAt interaction without holding a trace per slot.
type ma105TracingReader struct {
	r       *bytes.Reader
	h       hash.Hash
	n, stop int
}

func (r *ma105TracingReader) ReadAt(b []byte, off int64) (int, error) {
	var row [16]byte
	binary.LittleEndian.PutUint64(row[:], uint64(off))
	binary.LittleEndian.PutUint64(row[8:], uint64(len(b)))
	_, _ = r.h.Write(row[:])
	r.n++
	if r.n == r.stop {
		return 0, errors.New("test: unavailable source range")
	}
	return r.r.ReadAt(b, off)
}

func TestMA105GenericWalk(t *testing.T) {
	for _, path := range ma100Files(t) {
		if !strings.HasSuffix(path, ".dex") {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		f, err := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
		if err != nil {
			t.Fatal(err)
		}
		f.Lim.MaxSlots = 4 << 20
		for _, stop := range []int{0, 1, 2, 4, 8, 32, 256} {
			src := &ma105TracingReader{r: bytes.NewReader(raw), h: sha256.New(), stop: stop}
			h := sha256.New()
			slots := 0
			_, err := repDXWalkAtVisit(f, src, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
				var b [24]byte
				binary.LittleEndian.PutUint64(b[:], uint64(s.Off))
				binary.LittleEndian.PutUint32(b[8:], s.Val)
				binary.LittleEndian.PutUint32(b[12:], uint32(s.Prev))
				b[16], b[17], b[18], b[19], b[20] = s.Len, uint8(s.Enc), uint8(s.Space), uint8(s.Cls), uint8(s.Kind)
				_, _ = h.Write(b[:21])
				slots++
				return nil
			})
			if (err != nil) != (stop > 0 && src.n >= stop) {
				t.Fatalf("source termination %s %d %d %v", path, stop, src.n, err)
			}
			t.Logf("generic\t%s\t%d\t%d\t%x\t%d\t%x\t%v", filepath.Base(path), stop, src.n, src.h.Sum(nil), slots, h.Sum(nil), err)
		}
	}
}
