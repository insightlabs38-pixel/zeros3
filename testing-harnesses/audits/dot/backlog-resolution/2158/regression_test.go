package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"testing"
)

func TestBacklogNativeProofSinkAccounting2158(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	old, e := os.ReadFile("/tmp/zs-base215/zeros3.go")
	must(e)
	base := old[1<<20 : (1<<20)+(256<<10)]
	baseSHA := sha256.Sum256(base)
	// Actual native LZRC encoding of exact real source-derived literal programs
	// and a real native source copy. Distinct dictionary/raw modes control eligibility.
	modes := []byte{xdModeLZRC, xdModeDict | xdModeLZRC, 0, xdModeLZRC, xdModeLZRC}
	span := 64 << 10
	var target []byte
	var payloads [][]byte
	for i, mode := range modes {
		off := i * 4096
		lit := src[(2<<20)+i*span : (2<<20)+i*span+span-4096]
		prog := []byte{1, 0}
		prog = binary.AppendUvarint(prog, uint64(off))
		prog = binary.AppendUvarint(prog, 4096)
		prog = append(prog, 0)
		prog = binary.AppendUvarint(prog, uint64(len(lit)))
		prog = append(prog, lit...)
		target = append(target, base[off:off+4096]...)
		target = append(target, lit...)
		pay := prog
		if mode&xdModeLZRC != 0 {
			var dict, desc []byte
			if mode&xdModeDict != 0 {
				dict = base[:8192]
				desc = []byte{1, 0, 0}
				desc = binary.AppendUvarint(desc, uint64(len(dict)))
			}
			pay = xdLZRCPayload(prog, dict, len(prog)+1024)
			if pay == nil {
				t.Fatal("native LZRC did not encode actual source", i)
			}
			pay = append(desc, pay...)
		}
		payloads = append(payloads, pay)
	}
	sum := sha256.Sum256(target)
	header := append([]byte(xdMagic), xdVersionLZRC)
	header = binary.AppendUvarint(header, uint64(len(target)))
	header = append(header, sum[:]...)
	header = append(header, 1)
	header = append(header, baseSHA[:]...)
	header = binary.AppendUvarint(header, uint64(len(base)))
	header = binary.AppendUvarint(header, uint64(len(modes)))
	for i, mode := range modes {
		header = binary.AppendUvarint(header, uint64(span))
		header = append(header, mode)
		header = binary.AppendUvarint(header, uint64(len(payloads[i])))
	}
	blob := bytes.Clone(header)
	for _, x := range payloads {
		blob = append(blob, x...)
	}
	hdr, more, e := xdParseHeader(blob)
	must(e)
	if more || hdr.total != int64(len(blob)) || len(hdr.frames) != 5 {
		t.Fatal("actual native header")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	stage := func(parts ...[]byte) []authPiece {
		w := s.newAuthPieceWriter()
		for _, b := range parts {
			w.align(-1)
			n, e := w.Write(b)
			must(e)
			if n != len(b) {
				t.Fatal("staged short piece")
			}
		}
		ps, e := w.finish()
		must(e)
		return ps
	}
	prs := stage(append([][]byte{header}, payloads...)...)
	bps := stage(base)
	rec := &authRecord{SHA: sum, Size: int64(len(target)), Form: authFormDelta, Depth: 1, Bases: hdr.bases, Pieces: prs}
	br := &authRecord{SHA: baseSHA, Size: int64(len(base)), Form: authFormPin, Pieces: bps}

	ctx := context.Background()
	s.backgroundYield = ""
	// Real repeated native pin: authentic complete source byte slices.
	var parts [][]byte
	var content []byte
	for _, i := range []int{0, 1, 2, 3, 4, 5, 0, 1, 2, 0, 5, 4, 3, 0, 1} {
		x := src[(4<<20)+i*(64<<10) : (4<<20)+(i+1)*(64<<10)]
		parts = append(parts, x)
		content = append(content, x...)
	}
	pinPieces := stage(parts...)
	pin := &authRecord{SHA: sha256.Sum256(content), Size: int64(len(content)), Form: authFormPin, Pieces: pinPieces}
	for _, a := range []struct {
		name string
		rec  *authRecord
		pins map[[32]byte]*authRecord
		data []byte
	}{{"repeated-pin", pin, nil, content}, {"mixed-delta", rec, map[[32]byte]*authRecord{baseSHA: br}, target}} {
		var fetched0 int64
		var probes0 float64
		for i := range 4 {
			var sink io.Writer
			h := sha256.New()
			switch i {
			case 1:
				sink = io.Discard
			case 2:
				sink = h
			case 3:
				sink = &bytes.Buffer{}
			}
			got, probes, e := s.authProveWithOutput(ctx, a.rec, a.pins, 5, sink)
			must(e)
			if i == 0 {
				fetched0, probes0 = got, probes
			} else if got != fetched0 || probes != probes0 {
				t.Fatal("sink changed exact logical accounting", a.name, i, got, probes, fetched0, probes0)
			}
			if i == 2 && !bytes.Equal(h.Sum(nil), a.rec.SHA[:]) {
				t.Fatal("exact sink hash")
			}
			if i == 3 && !bytes.Equal(sink.(*bytes.Buffer).Bytes(), a.data) {
				t.Fatal("exact sink output")
			}
			t.Logf("actual %s sink=%d body=%d fetched=%d cold-probe=%f", a.name, i, a.rec.Size, got, probes)
		}
		if _, _, e := s.authProveWithOutput(ctx, a.rec, a.pins, 0, short2158{}); e == nil {
			t.Fatal("short sink accepted")
		}
	}
	// Separate real caller ReadAt schedules with a small explicit private LRU.
	// Price actual repeated eviction, not unique-only read geometry.
	for _, split := range []bool{false, true} {
		c := s.newAuthScanCtx()
		c.pieceCap = 128 << 10
		c.cc = nil
		body := &authPinBody{c: c, rec: pin}
		var traceN, traceBytes int64
		c.trace = func(k byte, _ [32]byte, off, n int64) {
			if k == 'c' {
				traceN++
				traceBytes += n
			}
		}
		var lru []authPiece
		var predicted, predReads, held int64
		touch := func(p authPiece) {
			for i, x := range lru {
				if x.SHA == p.SHA {
					lru = append(lru[:i], lru[i+1:]...)
					lru = append(lru, p)
					return
				}
			}
			for held+p.Len > c.pieceCap && len(lru) > 0 {
				held -= lru[0].Len
				lru = lru[1:]
			}
			lru = append(lru, p)
			held += p.Len
			predicted += p.Len
			predReads++
		}
		read := func(off, n int64) {
			var pos int64
			for _, p := range pin.Pieces {
				if pos < off+n && pos+p.Len > off {
					touch(p)
				}
				pos += p.Len
			}
			b := make([]byte, n)
			nn, e := body.ReadAt(b, off)
			must(e)
			if int64(nn) != n || !bytes.Equal(b, content[off:off+n]) {
				t.Fatal("exact direct pin read")
			}
		}
		// Same ordered logical bytes, split buffer size varies; random seeks separately.
		for off := int64(0); off < pin.Size; {
			n := min(int64(256<<10), pin.Size-off)
			if split {
				for at := off; at < off+n; {
					k := min(int64(4096), off+n-at)
					read(at, k)
					at += k
				}
			} else {
				read(off, n)
			}
			off += n
		}
		for _, off := range []int64{0, 64 << 10, 128 << 10, 0, 4 << 16, 64 << 10, 0} {
			read(off, 4096)
		}
		if c.fetched != predicted || c.st.pieceReads.Load() != predReads || c.st.pieceBytes.Load() != predicted || traceN != predReads || traceBytes != predicted {
			t.Fatal("actual repeated eviction accounting", split, c.fetched, predicted, c.st.pieceReads.Load(), predReads, traceN, traceBytes)
		}
		c.close()
		t.Logf("actual private repeated-pin split=%t fetched=%d reads=%d exact trace/LRU", split, predicted, predReads)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

type short2158 struct{}

func (short2158) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }
