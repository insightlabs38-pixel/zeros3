package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// DF16: version-2 delta envelopes (base-primed frames, shift-coded copies, split literals).

// df16History builds a JSON-like base, an edited target and an older second base, with literals that
// recur elsewhere in the base (the shape a borrowed dictionary serves).
func df16History(seed uint64, n int) (older, base, target []byte) {
	r := rand.New(rand.NewPCG(seed, 16))
	words := []string{"compat", "support", "version_added", "flags", "status", "deprecated", "standard_track", "experimental", "notes", "partial_implementation"}
	rec := func(i int) string {
		return fmt.Sprintf(`{"id":%d,"%s":{"chrome":"%d","firefox":"%d","%s":%t},"%s":"%s_%d"},`, i, words[r.IntN(len(words))], r.IntN(120), r.IntN(120),
			words[r.IntN(len(words))], r.IntN(2) == 0, words[r.IntN(len(words))], words[r.IntN(len(words))], r.IntN(900))
	}
	var b bytes.Buffer
	for i := 0; b.Len() < n; i++ {
		b.WriteString(rec(i))
	}
	base = b.Bytes()
	mut := func(src []byte, edits int) []byte {
		out := slices.Clone(src)
		for k := 0; k < edits; k++ {
			at := r.IntN(len(out) - 64)
			switch r.IntN(3) {
			case 0:
				out[at] = '0' + byte(r.IntN(10))
			case 1:
				out = slices.Concat(out[:at], []byte(rec(100000+k)), out[at:])
			default:
				out = slices.Concat(out[:at], out[at+r.IntN(40)+1:])
			}
		}
		return out
	}
	older = mut(base, len(base)/2000)
	target = mut(base, len(base)/600)
	return
}

func df16Match(t testing.TB, bases [][]byte, target []byte) []xdOp {
	x, err := dwDcoreBuildIndex(bases[:1], dwDcoreDefaultParams())
	mustOKTB(t, err)
	ops := x.Match(target)
	for k := 1; k < len(bases); k++ {
		xk, err := dwDcoreBuildIndex(bases[k:k+1], dwDcoreDefaultParams())
		mustOKTB(t, err)
		ops, _ = authRefine(ops, xk, k)
	}
	return xdFromDw(ops)
}

// df16RefDecode is an independent reference decoder for both envelope versions: it shares no parsing
// code with the engine. bases are in the header's order.
func df16RefDecode(blob []byte, bases [][]byte) ([]byte, error) {
	bad := errors.New("reference: invalid envelope")
	r := bytes.NewReader(blob)
	var magic [5]byte
	if _, err := io.ReadFull(r, magic[:]); err != nil || string(magic[:4]) != "ZS3D" || magic[4] < 1 || magic[4] > 2 {
		return nil, bad
	}
	size, err := binary.ReadUvarint(r)
	if err != nil {
		return nil, bad
	}
	var sum [32]byte
	io.ReadFull(r, sum[:])
	nb, _ := r.ReadByte()
	if int(nb) != len(bases) {
		return nil, bad
	}
	for i := 0; i < int(nb); i++ {
		var sha [32]byte
		io.ReadFull(r, sha[:])
		sz, _ := binary.ReadUvarint(r)
		if sha != sha256.Sum256(bases[i]) || int(sz) != len(bases[i]) {
			return nil, bad
		}
	}
	nf, _ := binary.ReadUvarint(r)
	type fr struct {
		span, plen uint64
		mode       byte
	}
	var frs []fr
	for i := uint64(0); i < nf; i++ {
		sp, _ := binary.ReadUvarint(r)
		m, _ := r.ReadByte()
		pl, err := binary.ReadUvarint(r)
		if err != nil || magic[4] == 1 && m > 1 || m > 15 {
			return nil, bad
		}
		frs = append(frs, fr{sp, pl, m})
	}
	rest, _ := io.ReadAll(r)
	var out []byte
	for _, f := range frs {
		if uint64(len(rest)) < f.plen {
			return nil, bad
		}
		pay := rest[:f.plen]
		rest = rest[f.plen:]
		prog := pay
		if f.mode&1 != 0 {
			var dict []byte
			if f.mode&2 != 0 {
				pr := bytes.NewReader(pay)
				cnt, _ := binary.ReadUvarint(pr)
				prev, end := -1, 0
				for k := uint64(0); k < cnt; k++ {
					b, _ := binary.ReadUvarint(pr)
					off, _ := binary.ReadUvarint(pr)
					n, _ := binary.ReadUvarint(pr)
					o := int(off)
					if int(b) == prev {
						o += end
					}
					if int(b) >= len(bases) || o+int(n) > len(bases[b]) {
						return nil, bad
					}
					dict = append(dict, bases[b][o:o+int(n)]...)
					prev, end = int(b), o+int(n)
				}
				pay = pay[len(pay)-pr.Len():]
			}
			var buf bytes.Buffer
			if _, err := io.Copy(&buf, flate.NewReaderDict(bytes.NewReader(pay), dict)); err != nil {
				return nil, bad
			}
			prog = buf.Bytes()
		}
		pr := bytes.NewReader(prog)
		var lits []byte
		if f.mode&4 != 0 {
			n, _ := binary.ReadUvarint(pr)
			lits = make([]byte, n)
			if _, err := io.ReadFull(pr, lits); err != nil {
				return nil, bad
			}
		}
		start := len(out)
		shift := map[uint64]int64{}
		for pr.Len() > 0 {
			tag, _ := pr.ReadByte()
			switch tag {
			case 0:
				n, _ := binary.ReadUvarint(pr)
				if f.mode&4 != 0 {
					out, lits = append(out, lits[:n]...), lits[n:]
				} else {
					l := make([]byte, n)
					io.ReadFull(pr, l)
					out = append(out, l...)
				}
			case 1, 2:
				b, _ := binary.ReadUvarint(pr)
				v, _ := binary.ReadUvarint(pr)
				n, _ := binary.ReadUvarint(pr)
				off := int64(v)
				if tag == 2 {
					off = int64(len(out)) + shift[b] + int64(v>>1)
					if v&1 == 1 {
						off = int64(len(out)) + shift[b] - int64(v>>1) - 1
					}
				}
				shift[b] = off - int64(len(out))
				out = append(out, bases[b][off:off+int64(n)]...)
			default:
				return nil, bad
			}
		}
		if uint64(len(out)-start) != f.span || len(lits) != 0 {
			return nil, bad
		}
	}
	if uint64(len(out)) != size || sha256.Sum256(out) != sum {
		return nil, bad
	}
	return out, nil
}

// df16EngineDecode reconstructs through the engine's parser with dictionaries taken from bases.
func df16EngineDecode(blob []byte, bases [][]byte) ([]byte, error) {
	h, more, err := xdParseHeader(blob)
	if err != nil || more {
		return nil, errDelta
	}
	dict := func(segs []xdDictSeg) ([]byte, error) {
		var d []byte
		for _, s := range segs {
			d = append(d, bases[s.base][s.off:s.off+s.n]...)
		}
		return d, nil
	}
	out := make([]byte, h.size)
	for i, f := range h.frames {
		ops, err := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], dict)
		if err != nil {
			return nil, err
		}
		for _, o := range ops {
			if o.base < 0 {
				copy(out[o.tpos:], o.lit)
			} else {
				copy(out[o.tpos:o.tpos+o.n], bases[o.base][o.off:o.off+o.n])
				for k, v := range o.res {
					out[o.tpos+int64(k)] += v
				}
			}
		}
	}
	if sha256.Sum256(out) != h.sha {
		return nil, errDelta
	}
	return out, nil
}

func df16Srcs(bases [][]byte) []xdSrc {
	var s []xdSrc
	for _, b := range bases {
		s = append(s, xdSrc{sha256.Sum256(b), b})
	}
	return s
}

// df16HeaderBases returns the bases in the envelope's header order.
func df16HeaderBases(t testing.TB, blob []byte, bases [][]byte) [][]byte {
	h, _, err := xdParseHeader(blob)
	mustOKTB(t, err)
	var out [][]byte
	for _, r := range h.bases {
		for _, b := range bases {
			if sha256.Sum256(b) == r.SHA {
				out = append(out, b)
			}
		}
	}
	return out
}

func TestDF16DefaultEnvelopeUnchanged(t *testing.T) {
	older, base, target := df16History(1, 1<<20)
	bases := [][]byte{base, older}
	ops := df16Match(t, bases, target)
	srcs := df16Srcs(bases)
	sum := sha256.Sum256(target)
	for _, span := range []int64{32 << 10, 128 << 10, 1 << 20} {
		legacy, _, err := xdEncodeOpsSum(srcs, ops, target, sum, span)
		mustOK(t, err)
		exact := (AuthPolicy{FrameSpan: span}).norm()
		exact.noResidual = true
		pol, _, err := xdEncodeOpsPol(srcs, ops, target, sum, exact.xdOpts())
		mustOK(t, err)
		ext, _, err := xdEncodeExt(srcs, ops, target, sum, span, 0, xdEncOpts{})
		mustOK(t, err)
		if !bytes.Equal(legacy, pol) || !bytes.Equal(legacy, ext) {
			t.Fatalf("span %d: exact-copy or extension-free envelope differs from version 1", span)
		}
		// DF25: the default also tries residual copies, frame by frame, only where smaller
		def, _, err := xdEncodeOpsPol(srcs, ops, target, sum, (AuthPolicy{FrameSpan: span}).norm().xdOpts())
		mustOK(t, err)
		if len(def) > len(legacy) || def[4] != xdVersion && def[4] != xdVersionResid {
			t.Fatalf("span %d: default envelope %d bytes, version %d (version 1: %d)", span, len(def), def[4], len(legacy))
		}
		if got, err := df16EngineDecode(def, df16HeaderBases(t, def, bases)); err != nil || !bytes.Equal(got, target) {
			t.Fatalf("span %d: default envelope: %v", span, err)
		}
	}
	// a random binary target exercises raw frames and literal splitting
	rnd := genRandomBytes(5, 700<<10)
	b2 := slices.Concat(rnd[:300<<10], genRandomBytes(6, 9000), rnd[300<<10:])
	s2 := df16Srcs([][]byte{rnd})
	o2 := df16Match(t, [][]byte{rnd}, b2)
	legacy, _, _ := xdEncodeOpsSum(s2, o2, b2, sha256.Sum256(b2), 64<<10)
	ext, _, _ := xdEncodeExt(s2, o2, b2, sha256.Sum256(b2), 64<<10, 0, xdEncOpts{})
	if !bytes.Equal(legacy, ext) {
		t.Fatal("extension-free framing differs on binary content")
	}
}

func TestDF16PrimedRoundTrip(t *testing.T) {
	older, base, target := df16History(2, 3<<20)
	for _, multi := range []bool{false, true} {
		bases := [][]byte{base}
		if multi {
			bases = append(bases, older)
		}
		ops := df16Match(t, bases, target)
		srcs := df16Srcs(bases)
		sum := sha256.Sum256(target)
		plain, _, err := xdEncodeOpsSum(srcs, ops, target, sum, 128<<10)
		mustOK(t, err)
		for _, o := range []xdEncOpts{
			{span: 128 << 10, dict: true},
			{span: 128 << 10, coding: true},
			{span: 128 << 10, dict: true, coding: true},
			{span: 512 << 10, program: 32 << 10, dict: true, coding: true},
			{span: 128 << 10, program: 16 << 10, dict: true},
			{span: 128 << 10, dict: true, coding: true, altSpan: 512 << 10, altProgram: 32 << 10},
		} {
			name := fmt.Sprintf("multi=%t/%+v", multi, o)
			blob, refs, err := xdEncodeOpsPol(srcs, ops, target, sum, o)
			mustOK(t, err)
			if len(refs) == 0 || blob[4] != xdVersionExt {
				t.Fatalf("%s: expected a version-2 envelope (version %d)", name, blob[4])
			}
			hb := df16HeaderBases(t, blob, bases)
			ref, err := df16RefDecode(blob, hb)
			if err != nil || !bytes.Equal(ref, target) {
				t.Fatalf("%s: reference decoder: %v", name, err)
			}
			got, err := df16EngineDecode(blob, hb)
			if err != nil || !bytes.Equal(got, target) {
				t.Fatalf("%s: engine decoder: %v", name, err)
			}
			if pieces := authPieceEnds(blob); pieces[len(pieces)-1] != len(blob) {
				t.Fatalf("%s: piece ends do not cover the envelope", name)
			}
			h, _, _ := xdParseHeader(blob)
			var dicts, v1 int
			for _, f := range h.frames {
				if f.mode&xdModeDict != 0 {
					dicts++
				}
				if f.mode <= 1 {
					v1++
				}
			}
			if o.dict && dicts == 0 {
				t.Fatalf("%s: no frame was primed", name)
			}
			if o.program == 0 && o.altSpan == 0 && len(blob) >= len(plain) {
				t.Fatalf("%s: %d bytes, not below the version-1 %d", name, len(blob), len(plain))
			}
			t.Logf("%s: %d -> %d bytes, %d frames, %d primed, %d version-1 modes", name, len(plain), len(blob), len(h.frames), dicts, v1)
		}
	}
}

// df16Primed returns a version-2 envelope with primed frames and its bases (header order).
func df16Primed(t testing.TB) ([]byte, [][]byte, []byte) { return df16PrimedN(t, 1<<20) }

func df16PrimedN(t testing.TB, n int) ([]byte, [][]byte, []byte) {
	_, base, target := df16History(3, n)
	ops := df16Match(t, [][]byte{base}, target)
	blob, _, err := xdEncodeOpsPol(df16Srcs([][]byte{base}), ops, target, sha256.Sum256(target), xdEncOpts{span: 128 << 10, dict: true, coding: true})
	mustOKTB(t, err)
	return blob, [][]byte{base}, target
}

func TestDF16PrimedRejectsCorruption(t *testing.T) {
	blob, bases, target := df16Primed(t)
	h, _, err := xdParseHeader(blob)
	mustOK(t, err)
	fi := -1
	for i, f := range h.frames {
		if f.mode&xdModeDict != 0 {
			fi = i
			break
		}
	}
	if fi < 0 {
		t.Fatal("no primed frame")
	}
	f := h.frames[fi]
	// header-level fences
	v1 := slices.Clone(blob)
	v1[4] = xdVersion
	if _, _, err := xdParseHeader(v1); err == nil {
		t.Fatal("a version-1 header accepted flag modes")
	}
	modeAt := -1
	{ // locate frame fi's mode byte by re-serializing the header prefix
		pos := 5 + len(binary.AppendUvarint(nil, uint64(h.size))) + 32 + 1
		for _, b := range h.bases {
			pos += 32 + len(binary.AppendUvarint(nil, uint64(b.Size)))
		}
		pos += len(binary.AppendUvarint(nil, uint64(len(h.frames))))
		for i, g := range h.frames {
			pos += len(binary.AppendUvarint(nil, uint64(g.span)))
			if i == fi {
				modeAt = pos
				break
			}
			pos += 1 + len(binary.AppendUvarint(nil, uint64(g.plen)))
		}
	}
	if blob[modeAt] != f.mode {
		t.Fatal("mode byte not located")
	}
	for _, m := range []byte{f.mode | 16, xdModeDict, xdModeDict | xdModeSplit} {
		b := slices.Clone(blob)
		b[modeAt] = m
		if _, _, err := xdParseHeader(b); err == nil {
			t.Fatalf("mode %#x accepted", m)
		}
	}
	payload := blob[f.poff : f.poff+f.plen]
	ok := func(segs []xdDictSeg) ([]byte, error) {
		var d []byte
		for _, s := range segs {
			d = append(d, bases[s.base][s.off:s.off+s.n]...)
		}
		return d, nil
	}
	if _, err := xdDecodeFrameWith(&h, fi, payload, ok); err != nil {
		t.Fatal(err)
	}
	if _, err := xdDecodeFrame(&h, fi, payload); err == nil {
		t.Fatal("a primed frame decoded without its dictionary")
	}
	if _, err := xdDecodeFrameWith(&h, fi, payload[:len(payload)-1], ok); err == nil {
		t.Fatal("truncated frame accepted")
	}
	short := func(segs []xdDictSeg) ([]byte, error) { d, _ := ok(segs); return d[:len(d)-1], nil }
	if _, err := xdDecodeFrameWith(&h, fi, payload, short); err == nil {
		t.Fatal("short dictionary accepted")
	}
	// a wrong dictionary either fails to decode or fails the envelope digest
	wrong := func(segs []xdDictSeg) ([]byte, error) {
		d, _ := ok(segs)
		d = slices.Clone(d)
		for i := range d {
			d[i] ^= 0x5a
		}
		return d, nil
	}
	if ops, err := xdDecodeFrameWith(&h, fi, payload, wrong); err == nil {
		good, _ := xdDecodeFrameWith(&h, fi, payload, ok)
		same := len(ops) == len(good)
		for i := 0; same && i < len(ops); i++ {
			same = ops[i].n == good[i].n && ops[i].off == good[i].off && bytes.Equal(ops[i].lit, good[i].lit)
		}
		if same {
			t.Fatal("a different dictionary reproduced the same program")
		}
	}
	// descriptor validation
	hdr := &xdHeader{ver: xdVersionExt, bases: []xdBaseRef{{Size: 100}, {Size: 50}}}
	desc := func(v ...uint64) []byte {
		var b []byte
		for _, x := range v {
			b = binary.AppendUvarint(b, x)
		}
		return b
	}
	for name, d := range map[string][]byte{
		"zero segments":       desc(0),
		"too many segments":   desc(17),
		"base out of range":   desc(1, 2, 0, 10),
		"offset beyond base":  desc(1, 0, 95, 10),
		"empty segment":       desc(1, 0, 0, 0),
		"decreasing bases":    desc(2, 1, 0, 10, 0, 0, 10),
		"gap past base end":   desc(2, 0, 0, 60, 0, 30, 20),
		"over the window":     desc(1, 0, 0, xdDictMax+1),
		"truncated":           desc(2, 0, 0, 10)[:3],
		"huge offset varint":  desc(1, 0, 1<<62, 1),
		"second base too far": desc(2, 0, 0, 10, 1, 45, 10),
	} {
		if _, _, err := xdParseDictDesc(hdr, d); err == nil {
			t.Fatalf("%s: descriptor accepted", name)
		}
	}
	if segs, _, err := xdParseDictDesc(hdr, desc(3, 0, 0, 10, 0, 5, 10, 1, 40, 10)); err != nil || segs[1].off != 15 || segs[2] != (xdDictSeg{1, 40, 10}) {
		t.Fatalf("valid descriptor: %v %v", segs, err)
	}
	// program-level fences: tag 2 needs the shift flag; split literals must be consumed exactly
	ph := &xdHeader{ver: xdVersionExt, bases: []xdBaseRef{{Size: 64}}, frames: []xdFrame{{span: 8}}}
	tag2 := []byte{2, 0, 0, 8}
	ph.frames[0].mode, ph.frames[0].plen = 0, int64(len(tag2))
	if _, err := xdDecodeFrame(ph, 0, tag2); err == nil {
		t.Fatal("tag 2 accepted without the shift flag")
	}
	ph.frames[0].mode = xdModeShift
	if ops, err := xdDecodeFrame(ph, 0, tag2); err != nil || ops[0].off != 0 {
		t.Fatalf("tag 2 with the shift flag: %v", err)
	}
	split := append(desc(10), []byte("0123456789")...)
	split = append(split, 0, 8) // only 8 of 10 literal bytes used
	ph.frames[0].mode, ph.frames[0].plen = xdModeSplit, int64(len(split))
	if _, err := xdDecodeFrame(ph, 0, split); err == nil {
		t.Fatal("unconsumed split literals accepted")
	}
	neg := []byte{2, 0, 1, 8} // zigzag -1 from offset 0
	ph.frames[0].mode, ph.frames[0].plen = xdModeShift, int64(len(neg))
	if _, err := xdDecodeFrame(ph, 0, neg); err == nil {
		t.Fatal("negative shifted offset accepted")
	}
	// bounded random corruption never yields different bytes silently
	r := rand.New(rand.NewPCG(9, 9))
	for k := 0; k < 300; k++ {
		b := slices.Clone(blob)
		for j := 0; j < 1+r.IntN(3); j++ {
			b[r.IntN(len(b))] ^= byte(1 + r.IntN(255))
		}
		if got, err := df16EngineDecode(b, bases); err == nil && !bytes.Equal(got, target) {
			t.Fatalf("trial %d: corrupt envelope decoded to different bytes", k)
		}
	}
}

func FuzzDF16Frame(f *testing.F) {
	blob, bases, _ := df16PrimedN(f, 160<<10) // small: setup runs in every fuzz worker
	h, _, _ := xdParseHeader(blob)
	for i, fr := range h.frames {
		if i < 6 {
			f.Add(fr.mode, blob[fr.poff:fr.poff+fr.plen])
		}
	}
	f.Add(byte(xdModeShift|xdModeSplit), []byte{3, 'a', 'b', 'c', 0, 3, 2, 0, 0, 5})
	f.Fuzz(func(t *testing.T, mode byte, payload []byte) {
		hh := h
		hh.frames = []xdFrame{{span: 1 << 20, mode: mode & 15, plen: int64(len(payload))}}
		if !xdModeValid(xdVersionExt, mode&15) {
			return
		}
		ops, err := xdDecodeFrameWith(&hh, 0, payload, func(segs []xdDictSeg) ([]byte, error) {
			var d []byte
			for _, s := range segs {
				d = append(d, bases[s.base][s.off:s.off+s.n]...)
			}
			return d, nil
		})
		if err != nil {
			return
		}
		var at int64
		for _, o := range ops {
			if o.tpos != at || o.n <= 0 || o.base >= 0 && o.off+o.n > hh.bases[o.base].Size {
				t.Fatalf("decoded op out of bounds: %+v", o)
			}
			at += o.n
		}
	})
}

func TestDF16FeatureFence(t *testing.T) {
	if x := (storeFormat{Features: []string{authXD2Feature}}).unknownFeature(); x != "" {
		t.Fatalf("this build does not know %q", x)
	}
	if !slices.Contains((&Store{}).AuthorityCaps().Features, authXD2Feature) {
		t.Fatal("transfer capabilities omit xd2")
	}
}

// df16Policy is the archive policy with the DF16 extensions.
func df16Policy(dict, coding bool, alt bool) OptimizePolicy {
	p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive", Locality: []int{0}}
	p.DeltaDict, p.DeltaCoding = dict, coding
	p.noLZRCFrames = true // the version-2 envelope under test (DF29 LZRC frames would make it version 4)
	p.noResidual = true   // and DF30's demoted residual frames outcode its primed frames on this history
	if alt {
		p.FrameAltSpan, p.FrameAltProgram = 512<<10, 32<<10
	}
	return p
}

func df16StoreHasXD2(t testing.TB, l *authLab) (v2 int) {
	t.Helper()
	for _, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOKTB(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		first, err := l.s.casRead(rec.Pieces[0].SHA)
		mustOKTB(t, err)
		if len(first) >= 5 && string(first[:4]) == xdMagic && first[4] == xdVersionExt {
			v2++
		}
	}
	return v2
}

func TestDF16NativePrimedLifecycle(t *testing.T) {
	older, base, target := df16History(4, 2<<20)
	l := newAuthLab(t)
	l.put("v0", older)
	l.put("v1", base)
	l.put("v2", target)
	rep := l.optimize(df16Policy(true, true, true))
	if rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	if df16StoreHasXD2(t, l) == 0 {
		t.Fatal("no version-2 envelope was published")
	}
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"xd2"`) {
		t.Fatalf("FORMAT.json does not carry xd2: %s", raw)
	}
	l.exact("primed")
	l.verifyOK("primed")
	// concurrent signed-path range reads
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			r := rand.New(rand.NewPCG(uint64(w), 1))
			for k := 0; k < 20; k++ {
				key := []string{"v0", "v1", "v2"}[r.IntN(3)]
				want := l.want[key]
				a := r.Int64N(int64(len(want)) - 1)
				b := min(int64(len(want))-1, a+r.Int64N(70<<10))
				if got := repReadAll(t, l.s, l.man(key), byteRange{a, b}); !bytes.Equal(got, want[a:b+1]) {
					errs <- fmt.Errorf("%s [%d,%d] differs", key, a, b)
					return
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	l.reclaim()
	l.close()
	l.open()
	l.exact("primed after reclamation and reopen")
	l.verifyOK("primed after reopen")
	// retire the oldest version: its dependents keep it as a body, reads and verify stay exact
	if err := l.s.DeleteObject("b", "v0"); err != nil {
		t.Fatal(err)
	}
	delete(l.want, "v0")
	l.reclaim()
	l.exact("after retiring v0")
	l.verifyOK("after retiring v0")
	// replanning after retirement keeps everything exact
	rep = l.optimize(df16Policy(true, true, true))
	if rep.Failed != 0 {
		t.Fatalf("replan: %+v", rep)
	}
	l.reclaim()
	l.exact("after replanning")
	l.verifyOK("after replanning")
	// retire every older version so the survivor's bases are retained bodies without a live object:
	// planning must rebuild primed dictionaries through the authority reader
	if err := l.s.DeleteObject("b", "v1"); err != nil {
		t.Fatal(err)
	}
	delete(l.want, "v1")
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	l.reclaim()
	l.exact("survivor over retained bases")
	if rep := l.optimize(df16Policy(true, true, true)); rep.Failed != 0 {
		t.Fatalf("replan over retained bases: %+v", rep)
	}
	l.reclaim()
	l.exact("after replanning over retained bases")
	l.verifyOK("after replanning over retained bases")
}

// TestDF16TransferTierRepair: a version-2 body exports with its closure and imports exactly, a peer
// without xd2 is refused, tier relocation keeps reads exact, and repair replaces the body.
func TestDF16TransferTierRepair(t *testing.T) {
	older, base, target := df16History(6, 1<<20)
	l := newAuthLab(t)
	l.put("v0", older)
	l.put("v1", base)
	l.put("v2", target)
	if rep := l.optimize(df16Policy(true, true, false)); rep.Failed != 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	var key string
	var sha [32]byte
	for k, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		first, err := l.s.casRead(rec.Pieces[0].SHA)
		mustOK(t, err)
		if first[4] == xdVersionExt {
			key, sha = k, rec.SHA
		}
	}
	if key == "" {
		t.Fatal("no version-2 body")
	}
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(sha, &wire))
	caps := l.s.AuthorityCaps()
	caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authXD2Feature })
	if err := l.s.ExportAuthorityClosureFor(sha, caps, nil, io.Discard); err == nil {
		t.Fatal("exported a version-2 closure to a peer without xd2")
	}
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dst.put(key, l.want[key])
	dst.exact("imported version-2 closure")
	dst.verifyOK("imported version-2 closure")
	raw, err := os.ReadFile(filepath.Join(dst.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"xd2"`) {
		t.Fatal("import did not raise xd2")
	}
	l.offline(func() {
		_, err := tierMove(l.dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
		mustOK(t, err)
	})
	l.exact("version-2 bodies in the cold tier")
	l.verifyOK("cold tier")
	mustOK(t, l.s.AuthorityRepairObject(sha, l.want[key]))
	l.exact("after repairing a version-2 body")
	l.verifyOK("after repair")
}
