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
	"testing"
)

// DF25: residual copies (version-3 delta envelopes).

// df25Reloc builds a code-like base holding little-endian 32-bit pointers into itself and a target in which
// a block was inserted near the front: every later pointer moves by the insertion length, so exact copies
// break at nearly every pointer while the bytes around them are unchanged.
func df25Reloc(seed uint64, n int) (base, target []byte) {
	r := rand.New(rand.NewPCG(seed, 25))
	ops := [][]byte{{0x48, 0x89, 0xe5}, {0x48, 0x83, 0xec, 0x20}, {0x31, 0xc0}, {0xc3}, {0x90}, {0x48, 0x8b, 0x45, 0xf8}}
	type ptr struct{ at, to int }
	var ptrs []ptr
	var b []byte
	for len(b) < n {
		for k := r.IntN(10) + 4; k > 0; k-- {
			b = append(b, ops[r.IntN(len(ops))]...)
		}
		b = append(b, 0xe8)
		ptrs = append(ptrs, ptr{len(b), r.IntN(n)})
		b = append(b, 0, 0, 0, 0)
	}
	ins := len(b) / 7
	shift := 37 + r.IntN(200)
	put := func(dst []byte, delta int) {
		for _, p := range ptrs {
			to := p.to
			if to >= ins {
				to += delta
			}
			binary.LittleEndian.PutUint32(dst[p.at:], uint32(to))
		}
	}
	base = slices.Clone(b)
	put(base, 0)
	put(b, shift)
	block := make([]byte, shift)
	for i := range block {
		block[i] = byte(r.IntN(256))
	}
	target = slices.Concat(b[:ins], block, b[ins:])
	return
}

func df25Encode(t testing.TB, bases [][]byte, target []byte, resid bool) []byte {
	t.Helper()
	p := (AuthPolicy{}).norm()
	p.noResidual = !resid
	p.noLZRCFrames = true // the version-3 envelope under test; DF29 covers LZRC frames (version 4)
	blob, _, err := xdEncodeOpsPol(df16Srcs(bases), df16Match(t, bases, target), target, sha256.Sum256(target), p.xdOpts())
	mustOKTB(t, err)
	return blob
}

// df25RefDecode is an independent reference decoder for envelope versions 1-3 without dictionaries: it shares
// no parsing code with the engine (bases in header order).
func df25RefDecode(blob []byte, bases [][]byte) ([]byte, error) {
	bad := errors.New("reference: invalid envelope")
	r := bytes.NewReader(blob)
	var magic [5]byte
	if _, err := io.ReadFull(r, magic[:]); err != nil || string(magic[:4]) != "ZS3D" || magic[4] < 1 || magic[4] > 3 {
		return nil, bad
	}
	size, _ := binary.ReadUvarint(r)
	var sum [32]byte
	io.ReadFull(r, sum[:])
	nb, _ := r.ReadByte()
	if int(nb) != len(bases) {
		return nil, bad
	}
	for range int(nb) {
		var sha [32]byte
		io.ReadFull(r, sha[:])
		binary.ReadUvarint(r)
	}
	nf, _ := binary.ReadUvarint(r)
	type fr struct {
		span, plen uint64
		mode       byte
	}
	var frs []fr
	for range nf {
		sp, _ := binary.ReadUvarint(r)
		m, _ := r.ReadByte()
		pl, err := binary.ReadUvarint(r)
		if err != nil || m&2 != 0 || magic[4] < 3 && m&16 != 0 {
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
		prog := rest[:f.plen]
		rest = rest[f.plen:]
		if f.mode&1 != 0 {
			var buf bytes.Buffer
			if _, err := io.Copy(&buf, flate.NewReader(bytes.NewReader(prog))); err != nil {
				return nil, bad
			}
			prog = buf.Bytes()
		}
		pr := bytes.NewReader(prog)
		take := func() []byte {
			n, _ := binary.ReadUvarint(pr)
			b := make([]byte, n)
			io.ReadFull(pr, b)
			return b
		}
		var res, lits []byte
		if f.mode&16 != 0 {
			res = take()
		}
		if f.mode&4 != 0 {
			lits = take()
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
			case 1, 2, 3:
				b, _ := binary.ReadUvarint(pr)
				v, _ := binary.ReadUvarint(pr)
				n, _ := binary.ReadUvarint(pr)
				off := int64(v)
				if tag >= 2 {
					off = int64(len(out)) + shift[b] + int64(v>>1)
					if v&1 == 1 {
						off = int64(len(out)) + shift[b] - int64(v>>1) - 1
					}
				}
				shift[b] = off - int64(len(out))
				at := len(out)
				out = append(out, bases[b][off:off+int64(n)]...)
				if tag == 3 {
					for k := range int(n) {
						out[at+k] += res[k]
					}
					res = res[n:]
				}
			default:
				return nil, bad
			}
		}
		if uint64(len(out)-start) != f.span || len(lits) != 0 || len(res) != 0 {
			return nil, bad
		}
	}
	if uint64(len(out)) != size || sha256.Sum256(out) != sum {
		return nil, bad
	}
	return out, nil
}

// df25Mem is an in-memory authBody.
type df25Mem []byte

func (m df25Mem) Size() int64 { return int64(len(m)) }
func (m df25Mem) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(m)) {
		return 0, io.EOF
	}
	n := copy(p, m[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// df25EngineRead reads [off, off+n) through the engine's frame decoder and executor (the served path).
func df25EngineRead(blob []byte, bases [][]byte, off, n int64) ([]byte, error) {
	h, more, err := xdParseHeader(blob)
	if err != nil || more {
		return nil, errDelta
	}
	var bs []authBody
	for _, b := range bases {
		bs = append(bs, df25Mem(b))
	}
	var x authExecState
	out := make([]byte, n)
	for at := int64(0); at < n; {
		pos := off + at
		fi := -1
		for i, f := range h.frames {
			if f.tpos <= pos && pos < f.tpos+f.span {
				fi = i
			}
		}
		if fi < 0 {
			return nil, errDelta
		}
		f := h.frames[fi]
		pr, err := xdLowerFrame(&h, fi, blob[f.poff:f.poff+f.plen], nil)
		if err != nil {
			return nil, err
		}
		k, err := x.run(pr, bs, out[at:min(n, f.tpos+f.span-off)], pos)
		if err != nil {
			return nil, err
		}
		at += int64(k)
	}
	return out, nil
}

func df25ModeCount(t testing.TB, blob []byte, mode byte) (n int) {
	h, _, err := xdParseHeader(blob)
	mustOKTB(t, err)
	for _, f := range h.frames {
		if f.mode&mode != 0 {
			n++
		}
	}
	return n
}

func TestDF25ResidualRoundTrip(t *testing.T) {
	for _, size := range []int{300 << 10, 2 << 20} {
		base, target := df25Reloc(uint64(size), size)
		exact := df25Encode(t, [][]byte{base}, target, false)
		blob := df25Encode(t, [][]byte{base}, target, true)
		if blob[4] != xdVersionResid || df25ModeCount(t, blob, xdModeResid) == 0 {
			t.Fatalf("%d: no residual frame (version %d)", size, blob[4])
		}
		if exact[4] != xdVersion {
			t.Fatalf("%d: the ablation is not a version-1 envelope", size)
		}
		if len(blob)*3 > len(exact)*2 {
			t.Fatalf("%d: residual envelope %d bytes, exact %d: expected at least 1.5x smaller", size, len(blob), len(exact))
		}
		t.Logf("%d: exact %d -> residual %d bytes", size, len(exact), len(blob))
		ref, err := df25RefDecode(blob, [][]byte{base})
		if err != nil || !bytes.Equal(ref, target) {
			t.Fatalf("%d: reference decoder: %v", size, err)
		}
		got, err := df16EngineDecode(blob, [][]byte{base})
		if err != nil || !bytes.Equal(got, target) {
			t.Fatalf("%d: engine decoder: %v", size, err)
		}
		r := rand.New(rand.NewPCG(uint64(size), 7))
		for k := 0; k < 200; k++ {
			a := r.Int64N(int64(len(target)))
			n := min(int64(len(target))-a, 1+r.Int64N(int64([]int{17, 4 << 10, 200 << 10}[k%3])))
			part, err := df25EngineRead(blob, [][]byte{base}, a, n)
			if err != nil || !bytes.Equal(part, target[a:a+n]) {
				t.Fatalf("%d: range [%d,+%d): %v", size, a, n, err)
			}
		}
	}
}

// Text and unrelated content: residual frames are chosen only where smaller, so nothing grows, and an
// envelope with no residual frame is the version-1 (or -2) one byte for byte.
func TestDF25ResidualNeverLarger(t *testing.T) {
	older, base, target := df16History(25, 1<<20)
	rnd := genRandomBytes(25, 600<<10)
	cases := []struct {
		name   string
		bases  [][]byte
		target []byte
	}{
		{"json", [][]byte{base, older}, target},
		{"random", [][]byte{rnd}, slices.Concat(rnd[:200<<10], genRandomBytes(26, 5000), rnd[200<<10:])},
		{"unrelated", [][]byte{rnd}, genRandomBytes(27, 300<<10)},
	}
	for _, c := range cases {
		exact := df25Encode(t, c.bases, c.target, false)
		blob := df25Encode(t, c.bases, c.target, true)
		if len(blob) > len(exact) {
			t.Fatalf("%s: residual envelope %d > exact %d", c.name, len(blob), len(exact))
		}
		if df25ModeCount(t, blob, xdModeResid) == 0 && !bytes.Equal(blob, exact) {
			t.Fatalf("%s: no residual frame, yet the envelope differs from the exact one", c.name)
		}
		hb := df16HeaderBases(t, blob, c.bases)
		if got, err := df16EngineDecode(blob, hb); err != nil || !bytes.Equal(got, c.target) {
			t.Fatalf("%s: decode: %v", c.name, err)
		}
		t.Logf("%s: exact %d, default %d bytes, version %d", c.name, len(exact), len(blob), blob[4])
	}
}

// df25Rewrite returns blob with frame fi's program replaced (DEFLATEd when the frame is), header lengths fixed.
func df25Rewrite(t testing.TB, blob []byte, fi int, edit func(prog []byte) []byte, mode byte) []byte {
	h, _, err := xdParseHeader(blob)
	mustOKTB(t, err)
	out := append([]byte(nil), blob[:5]...)
	out = binary.AppendUvarint(out, uint64(h.size))
	out = append(out, h.sha[:]...)
	out = append(out, byte(len(h.bases)))
	for _, b := range h.bases {
		out = append(out, b.SHA[:]...)
		out = binary.AppendUvarint(out, uint64(b.Size))
	}
	out = binary.AppendUvarint(out, uint64(len(h.frames)))
	var pays [][]byte
	for i, f := range h.frames {
		p, m := blob[f.poff:f.poff+f.plen], f.mode
		if i == fi {
			prog := p
			if m&xdModeDeflate != 0 {
				prog, err = xdInflate(p, 64<<20)
				mustOKTB(t, err)
			}
			p = edit(slices.Clone(prog))
			if m&xdModeDeflate != 0 {
				p = xdDeflate(p, 6)
			}
			m = mode
		}
		out = binary.AppendUvarint(out, uint64(f.span))
		out = append(out, m)
		out = binary.AppendUvarint(out, uint64(len(p)))
		pays = append(pays, p)
	}
	for _, p := range pays {
		out = append(out, p...)
	}
	return out
}

func TestDF25ResidualRejectsMalformed(t *testing.T) {
	base, target := df25Reloc(3, 400<<10)
	blob := df25Encode(t, [][]byte{base}, target, true)
	h, _, err := xdParseHeader(blob)
	mustOK(t, err)
	fi := -1
	for i, f := range h.frames {
		if f.mode&xdModeResid != 0 {
			fi = i
			break
		}
	}
	if fi < 0 {
		t.Fatal("no residual frame")
	}
	mode := h.frames[fi].mode
	decodes := func(b []byte) bool {
		// the engine opens an envelope only when its header accounts for every byte of the record
		if h, more, err := xdParseHeader(b); err != nil || more || h.total != int64(len(b)) {
			return false
		}
		got, err := df16EngineDecode(b, [][]byte{base})
		return err == nil && bytes.Equal(got, target)
	}
	if !decodes(df25Rewrite(t, blob, fi, func(p []byte) []byte { return p }, mode)) {
		t.Fatal("identity rewrite does not decode")
	}
	cases := map[string][]byte{
		// the residual flag in a version-2 envelope, and an unknown flag in version 3
		"v2 residual flag": func() []byte { b := slices.Clone(blob); b[4] = xdVersionExt; return b }(),
		"unknown flag":     df25Rewrite(t, blob, fi, func(p []byte) []byte { return p }, mode|32),
		// a residual frame read without its section, and a residual section a byte short or long
		"flag dropped": df25Rewrite(t, blob, fi, func(p []byte) []byte { return p }, mode&^xdModeResid),
		"section short": df25Rewrite(t, blob, fi, func(p []byte) []byte {
			n, w := binary.Uvarint(p)
			return slices.Concat(binary.AppendUvarint(nil, n-1), p[w:w+int(n)-1], p[w+int(n):])
		}, mode),
		"section long": df25Rewrite(t, blob, fi, func(p []byte) []byte {
			n, w := binary.Uvarint(p)
			return slices.Concat(binary.AppendUvarint(nil, n+1), p[w:w+int(n)], []byte{0}, p[w+int(n):])
		}, mode),
		"section overflow": df25Rewrite(t, blob, fi, func(p []byte) []byte {
			_, w := binary.Uvarint(p)
			return slices.Concat(binary.AppendUvarint(nil, 1<<62), p[w:])
		}, mode),
	}
	for name, b := range cases {
		if decodes(b) {
			t.Fatalf("%s: decoded", name)
		}
	}
	// a flipped residual byte changes the output: the digest check refuses it
	flip := df25Rewrite(t, blob, fi, func(p []byte) []byte {
		n, w := binary.Uvarint(p)
		if n > 0 {
			p[w+int(n)/2] ^= 1
		}
		return p
	}, mode)
	if decodes(flip) {
		t.Fatal("a corrupted residual decoded to the target")
	}
	for cut := 0; cut < len(blob); cut += 1 + len(blob)/97 {
		if decodes(slices.Clone(blob[:cut])) {
			t.Fatalf("truncated at %d decoded", cut)
		}
	}
}

func FuzzDF25ResidualFrame(f *testing.F) {
	base, target := df25Reloc(9, 16<<10)
	blob := df25Encode(f, [][]byte{base}, target, true)
	f.Add(blob)
	f.Add(blob[:len(blob)/2])
	f.Fuzz(func(t *testing.T, b []byte) {
		h, more, err := xdParseHeader(b)
		if err != nil || more || len(h.bases) != 1 || h.bases[0].Size != int64(len(base)) || h.size > 1<<20 {
			return
		}
		out := make([]byte, h.size)
		var x authExecState
		bs := []authBody{df25Mem(base)}
		for i, fr := range h.frames {
			if fr.poff+fr.plen > int64(len(b)) {
				return
			}
			pr, err := xdLowerFrame(&h, i, b[fr.poff:fr.poff+fr.plen], nil)
			if err != nil {
				return
			}
			for _, o := range pr.ops(nil, pr.tpos, pr.tpos+pr.span, len(pr.rel)) {
				if o.res != nil && int64(len(o.res)) != o.n {
					t.Fatalf("residual of %d bytes for a %d-byte copy", len(o.res), o.n)
				}
			}
			if _, err := x.run(pr, bs, out[fr.tpos:fr.tpos+fr.span], fr.tpos); err != nil {
				return
			}
		}
		if sha256.Sum256(out) == sha256.Sum256(target) && !bytes.Equal(out, target) {
			t.Fatal("digest collision")
		}
	})
}

func TestDF25FeatureFence(t *testing.T) {
	if x := (storeFormat{Features: []string{authXD3Feature}}).unknownFeature(); x != "" {
		t.Fatalf("this build does not know %q", x)
	}
	if !slices.Contains((&Store{}).AuthorityCaps().Features, authXD3Feature) {
		t.Fatal("transfer capabilities omit xd3")
	}
}

func df25StoreVersions(t testing.TB, l *authLab) map[byte]int {
	t.Helper()
	v := map[byte]int{}
	for _, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOKTB(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		first, err := l.s.casRead(rec.Pieces[0].SHA)
		mustOKTB(t, err)
		if len(first) >= 5 && string(first[:4]) == xdMagic {
			v[first[4]]++
		}
	}
	return v
}

// TestDF25NativeLifecycle: the default optimizer publishes residual bodies (raising xd3 first); reads,
// reopen, reclamation, retirement, prune, replanning, transfer (and refusal to a peer without xd3), tier
// relocation and repair all stay exact.
func TestDF25NativeLifecycle(t *testing.T) {
	v0, v1 := df25Reloc(41, 1<<20)
	_, v2 := df25Reloc(41, 1<<20) // same seed: v2 == v1 until edited
	v2 = slices.Clone(v2)
	for i := 1000; i < len(v2); i += 9973 {
		v2[i] ^= 0x5a
	}
	l := newAuthLab(t)
	l.put("v0", v0)
	l.put("v1", v1)
	l.put("v2", v2)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
	pol.noLZRCFrames = true // the version-3 envelope under test; TestDF29LZRCFrameLifecycle covers version 4
	rep := l.optimize(pol)
	if rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	if df25StoreVersions(t, l)[xdVersionResid] == 0 {
		t.Fatalf("no version-3 body published: %v", df25StoreVersions(t, l))
	}
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"xd3"`) {
		t.Fatalf("FORMAT.json does not carry xd3: %s", raw)
	}
	l.exact("residual")
	l.verifyOK("residual")
	r := rand.New(rand.NewPCG(5, 25))
	for k := 0; k < 60; k++ {
		key := []string{"v0", "v1", "v2"}[k%3]
		want := l.want[key]
		a := r.Int64N(int64(len(want)) - 1)
		b := min(int64(len(want))-1, a+r.Int64N(int64([]int{4 << 10, 64 << 10, 1 << 20}[k%3])))
		if got := repReadAll(t, l.s, l.man(key), byteRange{a, b}); !bytes.Equal(got, want[a:b+1]) {
			t.Fatalf("%s [%d,%d] differs", key, a, b)
		}
	}
	// transfer: a peer without xd3 is refused; one with it imports exactly
	var key string
	var sha [32]byte
	for k, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if rec != nil && rec.Form == authFormDelta {
			if first, err := l.s.casRead(rec.Pieces[0].SHA); err == nil && first[4] == xdVersionResid {
				key, sha = k, rec.SHA
			}
		}
	}
	caps := l.s.AuthorityCaps()
	caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authXD3Feature })
	if err := l.s.ExportAuthorityClosureFor(sha, caps, nil, io.Discard); err == nil {
		t.Fatal("exported a version-3 closure to a peer without xd3")
	}
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(sha, &wire))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dst.put(key, l.want[key])
	dst.exact("imported version-3 closure")
	dst.verifyOK("imported version-3 closure")
	if raw, _ := os.ReadFile(filepath.Join(dst.dir, "FORMAT.json")); !strings.Contains(string(raw), `"xd3"`) {
		t.Fatal("import did not raise xd3")
	}
	l.reclaim()
	l.close()
	l.open()
	l.exact("after reclamation and reopen")
	l.verifyOK("after reopen")
	mustOK(t, l.s.AuthorityRepairObject(sha, l.want[key]))
	l.exact("after repair")
	l.offline(func() {
		_, err := tierMove(l.dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
		mustOK(t, err)
	})
	l.exact("cold tier")
	// retire and prune the oldest versions: survivors keep their bases as bodies
	for _, k := range []string{"v0", "v1"} {
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	l.reclaim()
	l.exact("survivor over retained bases")
	if rep := l.optimize(pol); rep.Failed != 0 {
		t.Fatalf("replan: %+v", rep)
	}
	l.reclaim()
	l.exact("after replanning")
	l.verifyOK("after replanning")
	_ = fmt.Sprint
}
