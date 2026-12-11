package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

type ma1502Meter struct {
	from         io.ReaderAt
	calls, bytes int64
}

func (m *ma1502Meter) ReadAt(p []byte, off int64) (int, error) {
	n, e := m.from.ReadAt(p, off)
	m.calls++
	m.bytes += int64(n)
	return n, e
}

// Test-only all-raw encoder: one increasing body walk feeds the same
// full-pack SHA-256 and the same per-record/per-block digests. It never
// returns a candidate sidecar until the entire packed body proof matches.
func ma1502CoRead(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {
	entries, bodySHA, e := readPackLayout(f, size)
	if e != nil {
		return nil, e
	}
	for _, r := range entries {
		if r.codec != packCodecRaw {
			return nil, fmt.Errorf("all-raw fixture required")
		}
	}
	h := sha256.New()
	rawLog := remoteRawBlockLog
	bs := uint32(1) << rawLog
	align := (-objectOffset) & int64(bs-1)
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, rawLog, 0, 0, 0, 0, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(align))
	var data, buf []byte
	cursor, bodyEnd := int64(0), size-packFooterSize
	indexed := 0
	for _, r := range entries {
		off := int64(r.off)
		end := off + int64(r.stored)
		if cursor > off || end > bodyEnd {
			return nil, fmt.Errorf("unexpected pack geometry")
		}
		buf = slices.Grow(buf[:0], int(end-cursor))[:int(end-cursor)]
		if _, e = f.ReadAt(buf, cursor); e != nil {
			return nil, e
		}
		h.Write(buf)
		payload := buf[off-cursor:]
		cursor = end
		if r.logical <= bs {
			continue
		}
		if sha256.Sum256(payload) != r.sha {
			return nil, fmt.Errorf("raw record verification failed")
		}
		grid, count := rawGrid(off, int64(r.logical), align, rawLog)
		start := len(data)
		for k := range count {
			lo, hi := int64(0), grid-off
			if k > 0 {
				lo, hi = hi+(k-1)<<rawLog, hi+k<<rawLog
			}
			key := sha256.Sum256(payload[lo:min(int64(r.logical), hi)])
			data = append(data, key[:]...)
		}
		head = binary.LittleEndian.AppendUint64(head, r.off)
		head = append(head, remoteReadRaw, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(len(data)-start))
		indexed++
	}
	if _, e = io.Copy(h, io.NewSectionReader(f, cursor, bodyEnd-cursor)); e != nil {
		return nil, e
	}
	got := h.Sum(nil)
	if !bytes.Equal(got, bodySHA[:]) || hex.EncodeToString(got) != id {
		return nil, fmt.Errorf("raw pack proof failed")
	}
	if indexed == 0 {
		return nil, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(indexed))
	return append(head, data...), nil
}
func ma1502Fixtures(t testing.TB, makeName string) (*os.File, int64, string) {
	d := t.TempDir()
	s, e := OpenStore(d)
	mustOKTB(t, e)
	rng := rand.New(rand.NewPCG(381, 1502))
	rows := 160
	if makeName == "tiny" {
		rows = 640
	}
	b, e := s.newPackBuilder(tierCold, nil, rows)
	mustOKTB(t, e)
	for i := range rows {
		n := 72 << 10
		switch makeName {
		case "large":
			n = 80<<10 + (i%11)*7527
		case "mixed":
			if i%3 != 0 {
				n = 4096 + (i%11)*128
			}
		case "tiny":
			n = 4096 + (i%7)*752
		}
		p := make([]byte, n)
		for j := 0; j+8 <= len(p); j += 8 {
			binary.LittleEndian.PutUint64(p[j:], rng.Uint64())
		}
		sum := sha256.Sum256(p)
		b.addEncoded(sum, len(p), p, packCodecRaw)
	}
	p, _, e := b.Finish()
	mustOKTB(t, e)
	mustOKTB(t, s.Close())
	f, e := os.Open(p)
	mustOKTB(t, e)
	t.Cleanup(func() { f.Close() })
	fs, e := f.Stat()
	mustOKTB(t, e)
	return f, fs.Size(), hex.EncodeToString(b.sum[:])
}
func TestMA1502RawSidecarProofCoRead(t *testing.T) {
	for _, name := range []string{"large", "mixed", "tiny"} {
		f, n, id := ma1502Fixtures(t, name)
		for _, align := range []int64{0, 16379, 70931} {
			stock, edit := ma1502Meter{from: f}, ma1502Meter{from: f}
			a, e := buildRemoteReadIndex(&stock, n, id, align)
			mustOK(t, e)
			b, e := ma1502CoRead(&edit, n, id, align)
			mustOK(t, e)
			if !bytes.Equal(a, b) {
				t.Fatal("emitted sidecar differs", name, align)
			}
			t.Logf("MA1502 exact shape=%s align=%d pack=%d wire=%d stock_bytes=%d new_bytes=%d stock_calls=%d new_calls=%d digest=%x", name, align, n, len(a), stock.bytes, edit.bytes, stock.calls, edit.calls, sha256.Sum256(a))
		}
	}
}

var ma1502Size int

func BenchmarkMA1502BuildRawSidecar(b *testing.B) {
	for _, name := range []string{"large", "mixed", "tiny"} {
		f, n, id := ma1502Fixtures(b, name)
		for _, mode := range []string{"stock", "coread"} {
			fn := buildRemoteReadIndex
			if mode == "coread" {
				fn = ma1502CoRead
			}
			b.Run(name+"/"+mode, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(n)
				for b.Loop() {
					x, e := fn(f, n, id, 16379)
					if e != nil {
						b.Fatal(e)
					}
					ma1502Size = len(x)
				}
			})
		}
	}
}
