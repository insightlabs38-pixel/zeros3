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

type run305 struct {
	raw, normal, plain, meta []byte
	index                    []sealIndexEntry
	first, last              uint64
	rows                     int
}

func run305Load(t *testing.T, path string) run305 {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if len(b) < sealSegHeaderSize+32 || string(b[:4]) != sealRunMagic {
		t.Fatal("not actual native folded run", path)
	}
	full := sha256.Sum256(b[:len(b)-32])
	if !bytes.Equal(full[:], b[len(b)-32:]) {
		t.Fatal("native sealed run body digest")
	}
	m := sealSegMeta{Start: int64(binary.BigEndian.Uint64(b[24:32])), End: int64(binary.BigEndian.Uint64(b[32:40])), FirstSeq: binary.BigEndian.Uint64(b[40:48]), LastSeq: binary.BigEndian.Uint64(b[48:56]), Size: int64(len(b)), Run: true}
	n := int(binary.BigEndian.Uint32(b[56:60]))
	ixAt := len(b) - 32 - n*sealIndexEntrySize
	if ixAt < sealSegHeaderSize {
		t.Fatal("native run index")
	}
	idx, e := parseSealSegment([16]byte(b[8:24]), m, b[:sealSegHeaderSize], b[ixAt:len(b)-32])
	if e != nil {
		t.Fatal(e)
	}
	v := run305{raw: b, index: idx, first: m.FirstSeq, last: m.LastSeq}
	v.meta = append(bytes.Clone(b[:sealSegHeaderSize]), b[ixAt:]...)
	prev := v.first - 1
	for _, x := range idx {
		p, e := inflateSealBlock(b[x.compOff:x.compOff+x.compLen], x, path)
		if e != nil {
			t.Fatal(e)
		}
		v.plain = append(v.plain, p...)
		prev, e = scanRunBlock(p, prev, v.last, func(rec journalRecord) error {
			v.normal = append(v.normal, rec.recType)
			v.normal = binary.AppendUvarint(v.normal, rec.seq)
			v.normal = binary.AppendUvarint(v.normal, uint64(len(rec.payload)))
			v.normal = append(v.normal, rec.payload...)
			v.rows++
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	}
	return v
}
func run305Plain(t *testing.T, n []byte, first, last uint64) []byte {
	t.Helper()
	var out []byte
	prev := first - 1
	for len(n) > 0 {
		ty := n[0]
		n = n[1:]
		seq, k := binary.Uvarint(n)
		if k <= 0 || seq <= prev || seq > last {
			t.Fatal("invalid normalized sequence")
		}
		n = n[k:]
		l, k := binary.Uvarint(n)
		if k <= 0 || l > uint64(len(n)-k) {
			t.Fatal("invalid normalized row length")
		}
		n = n[k:]
		out = append(out, ty)
		out = binary.AppendUvarint(out, seq-prev)
		out = binary.AppendUvarint(out, l)
		out = append(out, n[:l]...)
		n = n[l:]
		prev = seq
	}
	return out
}
func run305Replay(t *testing.T, v run305, plain []byte) []byte {
	t.Helper()
	var out []byte
	out = append(out, v.meta[:sealSegHeaderSize]...)
	off := int64(0)
	for _, x := range v.index {
		if off+x.logLen > int64(len(plain)) {
			t.Fatal("plain geometry")
		}
		body := plain[off : off+x.logLen]
		off += x.logLen
		// Existing exact Go flate producer and pinned level, same source/compiler.
		p := xdDeflate(body, sealFlateLevel)
		if int64(len(p)) != x.compLen || !bytes.Equal(p, v.raw[x.compOff:x.compOff+x.compLen]) {
			t.Fatal("not producer-identical reencode")
		}
		out = append(out, p...)
	}
	if off != int64(len(plain)) {
		t.Fatal("trailing plaintext")
	}
	out = append(out, v.meta[sealSegHeaderSize:]...)
	if !bytes.Equal(out, v.raw) {
		t.Fatal("native full run byte reassembly")
	}
	return out
}
func run305Delta(t *testing.T, a, b []byte) ([]byte, time.Duration, time.Duration) {
	t.Helper()
	at := time.Now()
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(x.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 128 << 10, program: 32 << 10, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	blob, e = xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	enc := time.Since(at)
	at = time.Now()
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
				continue
			}
			if o.base != 0 || o.off+o.n > int64(len(a)) {
				t.Fatal("base geometry")
			}
			if o.res == nil {
				result = append(result, a[o.off:o.off+o.n]...)
			} else {
				for j := int64(0); j < o.n; j++ {
					result = append(result, a[o.off+j]+o.res[j])
				}
			}
		}
	}
	dec := time.Since(at)
	if !bytes.Equal(result, b) {
		t.Fatal("exact native delta")
	}
	return blob, enc, dec
}
func TestBacklogRun305(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_305_FIXTURES")
	for _, ret := range []int{0, 2} {
		t.Run(fmt.Sprint(ret), func(t *testing.T) {
			aa, e := filepath.Glob(filepath.Join(root, fmt.Sprintf("retain-%d", ret), "gen-2", "run-*"))
			if e != nil || len(aa) != 1 {
				t.Fatal("actual old folded run", aa, e)
			}
			bb, e := filepath.Glob(filepath.Join(root, fmt.Sprintf("retain-%d", ret), "gen-3", "run-*"))
			if e != nil || len(bb) != 1 {
				t.Fatal("actual new folded run", bb, e)
			}
			a, b := run305Load(t, aa[0]), run305Load(t, bb[0])
			if !bytes.Equal(run305Plain(t, a.normal, a.first, a.last), a.plain) || !bytes.Equal(run305Plain(t, b.normal, b.first, b.last), b.plain) {
				t.Fatal("exact normalized row stream")
			}
			rawDelta, re, rd := run305Delta(t, a.raw, b.raw)
			plainDelta, pe, pd := run305Delta(t, a.plain, b.plain)
			normDelta, ne, nd := run305Delta(t, a.normal, b.normal)
			at := time.Now()
			run305Replay(t, b, b.plain)
			replay := time.Since(at)
			const refCharge = 64 // explicit old/new file digests, conservative metadata charge; not wire format.
			t.Logf("retain=%d old_file=%s new_file=%s old_sha=%x new_sha=%x native_old=%d native_new=%d old_rows=%d new_rows=%d old_plain=%d new_plain=%d old_norm=%d new_norm=%d new_blocks=%d frame_meta=%d raw_delta=%d plain_delta_plus_meta=%d normalized_delta_plus_meta=%d raw_encode=%s raw_decode=%s plain_encode=%s plain_decode=%s normalized_encode=%s normalized_decode=%s exact_reencode=%s", ret, filepath.Base(aa[0]), filepath.Base(bb[0]), sha256.Sum256(a.raw), sha256.Sum256(b.raw), len(a.raw), len(b.raw), a.rows, b.rows, len(a.plain), len(b.plain), len(a.normal), len(b.normal), len(b.index), len(b.meta), len(rawDelta)+refCharge, len(plainDelta)+len(b.meta)+refCharge, len(normDelta)+len(b.meta)+refCharge, re, rd, pe, pd, ne, nd, replay)
		})
	}
}
