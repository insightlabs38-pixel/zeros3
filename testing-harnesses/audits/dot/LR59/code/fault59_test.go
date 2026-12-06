package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Fault is a closed underlying ReaderAt after a chosen range call. Nothing
// is served or shipped; compare exact non-network source traces only.
type lr59FaultMeter struct {
	inner     io.ReaderAt
	at, calls int
	trace     []byte
}

func (m *lr59FaultMeter) ReadAt(p []byte, off int64) (int, error) {
	m.calls++
	m.trace = binary.LittleEndian.AppendUint64(m.trace, uint64(off))
	m.trace = binary.LittleEndian.AppendUint64(m.trace, uint64(len(p)))
	if m.calls == m.at {
		return 0, os.ErrClosed
	}
	return m.inner.ReadAt(p, off)
}
func TestLR59NativeReadTrace(t *testing.T) {
	for _, p := range lr59LocalDex(t) {
		f, w, mask, _, ext := lr59Extract(t, p)
		for _, at := range []int{0, 1, 2, 5, 16, min(len(ext), 128), min(len(ext), 4096)} {
			m := &lr59FaultMeter{inner: mask, at: at}
			_, e := repDXnewOffCoderAt(f, w, m, 3)
			if at == 0 && e != nil {
				t.Fatal(e)
			}
			if at > 0 && at <= m.calls && !errors.Is(e, os.ErrClosed) {
				t.Fatal("lost underlying read fault", at, e)
			}
			t.Logf("trace\t%s\t%d\t%d\t%x\t%v", filepath.Base(p), at, m.calls, sha256.Sum256(m.trace), e)
		}
	}
}
func TestLR59IdenticalReaderBoundaries(t *testing.T) {
	b := bytes.Repeat([]byte{0xcc}, 1<<18)
	tagn := [3]byte{'O', 0x80, 0x12}
	scratch := make([]byte, 32<<10)
	var section io.SectionReader
	h := sha256.New()
	for _, n := range []int64{0, 1, 32, 52, 53, 56, 64, 4096, 32767, 32768, 32770, 65536, 1 << 17} {
		for _, at := range []int{0, 1, 2, 4} {
			for _, offset := range []int64{0, 12, 1 << 17, 1<<18 - 32} {
				e := lr59Extent{0x1280, offset, n}
				ref := &lr59FaultMeter{inner: bytes.NewReader(b), at: at}
				got := &lr59FaultMeter{inner: bytes.NewReader(b), at: at}
				want, we := lr59Stock(ref, e, scratch)
				h.Reset()
				h.Write(tagn[:])
				section = *io.NewSectionReader(got, e.off, e.n)
				_, ge := io.CopyBuffer(h, &section, scratch)
				var out [32]byte
				h.Sum(out[:0])
				if !bytes.Equal(ref.trace, got.trace) || want != out || fmt.Sprint(we) != fmt.Sprint(ge) {
					t.Fatal(n, at, offset, we, ge)
				}
			}
		}
	}
}
