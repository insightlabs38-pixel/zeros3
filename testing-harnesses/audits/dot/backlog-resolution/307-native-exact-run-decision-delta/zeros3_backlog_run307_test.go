package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type run307Sink struct {
	plain bytes.Buffer
	units [][]byte
}

func (s *run307Sink) Plain(b []byte) error { _, e := s.plain.Write(b); return e }
func (s *run307Sink) Unit(i int, b []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("unit order")
	}
	s.units = append(s.units, bytes.Clone(b))
	return nil
}
func run307Write(b, part []byte) []byte {
	b = binary.AppendUvarint(b, uint64(len(part)))
	return append(b, part...)
}
func run307IR(t *testing.T, v run305) []byte {
	t.Helper()
	var out []byte
	out = binary.AppendUvarint(out, uint64(len(v.index)))
	for _, x := range v.index {
		cmp := v.raw[x.compOff : x.compOff+x.compLen]
		var sink run307Sink
		st, rest, e := repIREncodeStream(bytes.NewReader(cmp), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1, PlainHint: x.logLen}, &sink)
		if e != nil || st == nil || len(rest) != 0 || st.PlainLen != x.logLen || !bytes.Equal(sink.plain.Bytes(), v.plain[x.logOff:x.logOff+x.logLen]) {
			t.Fatal("actual complete native exact IR", e, len(rest))
		}
		out = run307Write(out, st.Skeleton)
		out = binary.AppendUvarint(out, uint64(len(sink.units)))
		for _, u := range sink.units {
			out = run307Write(out, u)
		}
	}
	return out
}
func run307Get(t *testing.T, b *[]byte) uint64 {
	t.Helper()
	n, k := binary.Uvarint(*b)
	if k <= 0 {
		t.Fatal("reference framing")
	}
	*b = (*b)[k:]
	return n
}
func run307Part(t *testing.T, b *[]byte) []byte {
	t.Helper()
	n := run307Get(t, b)
	if n > uint64(len(*b)) {
		t.Fatal("reference part length")
	}
	p := (*b)[:n]
	*b = (*b)[n:]
	return p
}
func run307Replay(t *testing.T, v run305, plain, ir []byte) []byte {
	t.Helper()
	n := run307Get(t, &ir)
	if n != uint64(len(v.index)) {
		t.Fatal("reference IR blocks")
	}
	out := bytes.Clone(v.meta[:sealSegHeaderSize])
	for _, x := range v.index {
		sk := run307Part(t, &ir)
		n := run307Get(t, &ir)
		if n > uint64(len(ir)) {
			t.Fatal("reference unit count")
		}
		us := make([][]byte, int(n))
		for i := range us {
			us[i] = run307Part(t, &ir)
		}
		var cmp bytes.Buffer
		e := repIRReconstructStream(&cmp, sk, func(i int) ([]byte, error) {
			if i < 0 || i >= len(us) {
				return nil, fmt.Errorf("reference unit index")
			}
			return us[i], nil
		}, bytes.NewReader(plain[x.logOff:x.logOff+x.logLen]), repIRStreamDecodeOptions{Workers: 1})
		if e != nil || int64(cmp.Len()) != x.compLen || !bytes.Equal(cmp.Bytes(), v.raw[x.compOff:x.compOff+x.compLen]) {
			t.Fatal("native exact token replay", e)
		}
		out = append(out, cmp.Bytes()...)
	}
	if len(ir) != 0 {
		t.Fatal("native IR trailing")
	}
	out = append(out, v.meta[sealSegHeaderSize:]...)
	if !bytes.Equal(out, v.raw) {
		t.Fatal("complete original run SHA")
	}
	return out
}
func run307Apply(t *testing.T, blob, base []byte) []byte {
	t.Helper()
	h, more, e := xdParseHeader(blob)
	if e != nil || more {
		t.Fatal(e)
	}
	var result []byte
	for i, f := range h.frames {
		p, e := xdDecodeFrame(&h, i, blob[f.poff:f.poff+f.plen])
		if e != nil {
			t.Fatal(e)
		}
		for _, o := range p {
			if o.base < 0 {
				result = append(result, o.lit...)
			} else {
				if o.base != 0 || o.off < 0 || o.off+o.n > int64(len(base)) {
					t.Fatal("base geometry")
				}
				if o.res == nil {
					result = append(result, base[o.off:o.off+o.n]...)
				} else {
					for j := int64(0); j < o.n; j++ {
						result = append(result, base[o.off+j]+o.res[j])
					}
				}
			}
		}
	}
	return result
}
func TestBacklogRun307(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_305_FIXTURES")
	for _, ret := range []int{0, 2} {
		t.Run(fmt.Sprint(ret), func(t *testing.T) {
			aa, e := filepath.Glob(filepath.Join(root, fmt.Sprintf("retain-%d", ret), "gen-2", "run-*"))
			if e != nil || len(aa) != 1 {
				t.Fatal(aa, e)
			}
			bb, e := filepath.Glob(filepath.Join(root, fmt.Sprintf("retain-%d", ret), "gen-3", "run-*"))
			if e != nil || len(bb) != 1 {
				t.Fatal(bb, e)
			}
			a, b := run305Load(t, aa[0]), run305Load(t, bb[0])
			at := time.Now()
			ai, bi := run307IR(t, a), run307IR(t, b)
			analysis := time.Since(at)
			// Verify both original run files using their exact native decisions, with
			// no reliance on the current DEFLATE encoder at reconstruction time.
			run307Replay(t, a, a.plain, ai)
			run307Replay(t, b, b.plain, bi)
			pb, _, _ := run305Delta(t, a.plain, b.plain)
			ib, ie, id := run305Delta(t, ai, bi)
			ci := xdDeflate(bi, 6)
			// Actual decoded delta output flows into exact stream reconstruction.
			at = time.Now()
			plain := run307Apply(t, pb, a.plain)
			ir := run307Apply(t, ib, ai)
			out := run307Replay(t, b, plain, ir)
			deltaReplay := time.Since(at)
			if sha256.Sum256(out) != sha256.Sum256(b.raw) {
				t.Fatal("resulting full native run digest")
			}
			at = time.Now()
			ir, e = xdInflate(ci, int64(len(bi)))
			if e != nil {
				t.Fatal(e)
			}
			out = run307Replay(t, b, plain, ir)
			fullReplay := time.Since(at)
			if !bytes.Equal(out, b.raw) {
				t.Fatal("compressed decision replay")
			}
			const refs = 72
			t.Logf("retain=%d native_new=%d decoded_delta=%d old_ir=%d new_ir=%d full_counted_ir=%d decision_delta=%d plain_delta_plus_full_ir=%d plain_delta_plus_delta_ir=%d metadata=%d analysis=%s delta_ir_encode=%s delta_ir_decode=%s complete_delta_pipeline=%s complete_full_ir_pipeline=%s target_sha=%x", ret, len(b.raw), len(pb), len(ai), len(bi), len(ci), len(ib), len(pb)+len(ci)+len(b.meta)+refs, len(pb)+len(ib)+len(b.meta)+refs, len(b.meta), analysis, ie, id, deltaReplay, fullReplay, sha256.Sum256(out))
		})
	}
}
