package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func dex111cpu() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}

type dex111stream struct {
	data, table []byte
	sha         [32]byte
	duration    time.Duration
}

func dex111make(t *testing.T, raw []byte, dir string) dex111stream {
	t.Helper()
	r := bytes.NewReader(raw)
	at, cpu := time.Now(), dex111cpu()
	f, e := repDXParse(r, int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
	if e != nil {
		t.Fatal("DEX parse", e)
	}
	var z bytes.Buffer
	var lens []int
	rep, e := repDXEncodeAt(f, r, repDXStreamConfig{Auto: 12, TempDir: dir, Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { lens = append(lens, len(b)); _, e := z.Write(b); return e }})
	if e != nil {
		t.Fatal("canonical stream", e)
	}
	elapsed := time.Since(at)
	meta := binary.AppendUvarint(nil, uint64(len(rep.Meta)))
	meta = append(meta, rep.Meta...)
	meta = binary.AppendUvarint(meta, uint64(len(lens)))
	for _, n := range lens {
		meta = binary.AppendUvarint(meta, uint64(n))
	}
	s := dex111stream{z.Bytes(), meta, sha256.Sum256(z.Bytes()), dex111cpu() - cpu}
	t.Logf("canonical raw=%d stream=%d meta=%d groups=%d CPU=%s wall=%s stream_sha=%x", len(raw), len(s.data), len(meta), len(lens), s.duration, elapsed, s.sha)
	if !bytes.Equal(dex111decode(t, s.data, s.table), raw) {
		t.Fatal("native canonical roundtrip")
	}
	return s
}
func dex111decode(t *testing.T, stream, table []byte) []byte {
	t.Helper()
	v, n := binary.Uvarint(table)
	if n <= 0 || int(v) > len(table)-n {
		t.Fatal("table meta")
	}
	meta := table[n : n+int(v)]
	b := table[n+int(v):]
	count, k := binary.Uvarint(b)
	if k <= 0 {
		t.Fatal("table groups")
	}
	b = b[k:]
	offs := make([]int, int(count)+1)
	for i := range int(count) {
		n, w := binary.Uvarint(b)
		if w <= 0 || int(n) > len(stream)-offs[i] {
			t.Fatal("table span")
		}
		b = b[w:]
		offs[i+1] = offs[i] + int(n)
	}
	if len(b) != 0 || offs[len(offs)-1] != len(stream) {
		t.Fatal("table sum")
	}
	vout, e := repDXDecodeFrom(meta, int(count), func(i int) ([]byte, error) { return stream[offs[i]:offs[i+1]:offs[i+1]], nil })
	if e != nil {
		t.Fatal("native decoder", e)
	}
	return vout
}
func dex111delta(t *testing.T, a, b []byte) []byte {
	t.Helper()
	at, cpu := time.Now(), dex111cpu()
	index, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(index.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	out, e := xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(dex111apply(t, a, out), b) {
		t.Fatal("delta identity")
	}
	t.Logf("native delta base=%d target=%d envelope=%d published=%d CPU=%s wall=%s", len(a), len(b), len(blob), len(out), dex111cpu()-cpu, time.Since(at))
	return out
}
func dex111apply(t *testing.T, a, blob []byte) []byte {
	t.Helper()
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) || len(h.bases) != 1 || h.bases[0].SHA != sha256.Sum256(a) {
		t.Fatal("native envelope proof", e)
	}
	var out []byte
	for i, f := range h.frames {
		p, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
		if e != nil {
			t.Fatal(e)
		}
		for _, o := range p.ops(nil, p.tpos, p.tpos+p.span, len(p.rel)) {
			if o.base < 0 {
				out = append(out, o.lit...)
				continue
			}
			if o.base != 0 || o.off < 0 || o.off+o.n > int64(len(a)) {
				t.Fatal("base geometry")
			}
			z := a[o.off : o.off+o.n]
			if o.res != nil {
				for j, v := range z {
					out = append(out, v+o.res[j])
				}
			} else {
				out = append(out, z...)
			}
		}
	}
	if int64(len(out)) != h.size || sha256.Sum256(out) != h.sha {
		t.Fatal("native target digest")
	}
	return out
}

type dex111item struct {
	kind byte
	raw  []byte
}
type dex111row struct {
	ids  [][32]byte
	sha  [32]byte
	size int
}

func dex111pack(t *testing.T, s *Store, items []dex111item, arm string) ([][]byte, int64) {
	t.Helper()
	comp := newPackCompressor()
	comp.static = true
	b, e := s.newPackBuilder(tierHot, comp, 128)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	rows := make([]dex111row, len(items))
	recipe := []byte("DX111")
	at, cpu := time.Now(), dex111cpu()
	for i, x := range items {
		row := &rows[i]
		row.sha = sha256.Sum256(x.raw)
		row.size = len(x.raw)
		add := func(p []byte) {
			id := sha256.Sum256(p)
			row.ids = append(row.ids, id)
			if !seen[id] {
				seen[id] = true
				b.Add(id, p)
			}
		}
		if x.kind == 1 {
			for off := 0; off < len(x.raw); off += xdPieceSize {
				add(x.raw[off:min(off+xdPieceSize, len(x.raw))])
			}
		} else {
			ch := newCDCChunker(bytes.NewReader(x.raw))
			for {
				p, e := ch.nextView()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				add(p)
			}
			ch.release()
		}
		recipe = append(recipe, x.kind)
		recipe = append(recipe, row.sha[:]...)
		recipe = binary.AppendUvarint(recipe, uint64(row.size))
		recipe = binary.AppendUvarint(recipe, uint64(len(row.ids)))
		for _, id := range row.ids {
			recipe = append(recipe, id[:]...)
		}
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	info, entries, e := verifyPackFile(path)
	if e != nil || len(entries) != len(seen) {
		t.Fatal("pack proof", e, len(entries), len(seen))
	}
	by := map[[32]byte]packEntry{}
	for _, p := range entries {
		by[p.sha] = p
	}
	st := &packState{packs: []packInfo{info}}
	// Replay the ordered digest recipe from native verified record reads.
	out := make([][]byte, len(rows))
	d := recipe[5:]
	read := func() uint64 {
		v, n := binary.Uvarint(d)
		if n <= 0 {
			t.Fatal("recipe integer")
		}
		d = d[n:]
		return v
	}
	for i, row := range rows {
		if d[0] != items[i].kind || !bytes.Equal(d[1:33], row.sha[:]) {
			t.Fatal("recipe header")
		}
		d = d[33:]
		if int(read()) != row.size || int(read()) != len(row.ids) {
			t.Fatal("recipe geometry")
		}
		var z bytes.Buffer
		for _, id := range row.ids {
			if !bytes.Equal(d[:32], id[:]) {
				t.Fatal("recipe digest")
			}
			d = d[32:]
			pe, ok := by[id]
			if !ok {
				t.Fatal("record missing")
			}
			p, e := st.readPacked(id, packLoc{pack: 0, tier: tierHot, codec: pe.codec, stored: pe.stored, logical: pe.logical, off: pe.off})
			if e != nil {
				t.Fatal(e)
			}
			z.Write(p)
		}
		out[i] = z.Bytes()
		if len(out[i]) != row.size || sha256.Sum256(out[i]) != row.sha {
			t.Fatal("native exact read")
		}
	}
	if len(d) != 0 {
		t.Fatal("recipe tail")
	}
	total := info.size + int64(len(recipe))
	t.Logf("arm=%s pack=%d allocated=%d recipe=%d total=%d unique=%d CPU=%s wall=%s", arm, info.size, allocatedBytes(path), len(recipe), total, len(seen), dex111cpu()-cpu, time.Since(at))
	return out, total
}
func TestBacklogDex111(t *testing.T) {
	root := os.Getenv("ZEROS3_DEX111_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, pair := range [][2]string{{"calendar-23", "calendar-24"}, {"calendar-24", "calendar-25"}, {"kiss-228", "kiss-229"}, {"loop-20300", "loop-20301"}, {"loop-20301", "loop-20302"}} {
		t.Run(pair[0]+"-"+pair[1], func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(root, pair[0]+".dex"))
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, pair[1]+".dex"))
			if e != nil {
				t.Fatal(e)
			}
			sa, sb := dex111make(t, a, s.root+"/tmp"), dex111make(t, b, s.root+"/tmp")
			rawDelta := dex111delta(t, a, b)
			streamDelta := dex111delta(t, sa.data, sb.data)
			proof := append([]byte("DXBASE"), sa.sha[:]...)
			proof = binary.AppendUvarint(proof, uint64(len(sa.data)))
			r, pc := dex111pack(t, s, []dex111item{{0, a}, {1, rawDelta}}, "raw")
			if !bytes.Equal(dex111apply(t, r[0], r[1]), b) {
				t.Fatal("raw native restore")
			}
			r, sc := dex111pack(t, s, []dex111item{{0, sa.data}, {0, sa.table}, {1, streamDelta}, {0, sb.table}}, "stored-stream")
			if !bytes.Equal(dex111decode(t, r[0], r[1]), a) || !bytes.Equal(dex111decode(t, dex111apply(t, r[0], r[2]), r[3]), b) {
				t.Fatal("stored canonical restore")
			}
			r, dc := dex111pack(t, s, []dex111item{{0, a}, {0, proof}, {1, streamDelta}, {0, sb.table}}, "derived-stream")
			deriv := dex111make(t, r[0], s.root+"/tmp")
			if !bytes.Equal(r[1][:6], []byte("DXBASE")) || !bytes.Equal(r[1][6:38], deriv.sha[:]) {
				t.Fatal("derived base identity")
			}
			n, w := binary.Uvarint(r[1][38:])
			if w <= 0 || 38+w != len(r[1]) || int(n) != len(deriv.data) {
				t.Fatal("derived base length")
			}
			if !bytes.Equal(dex111decode(t, dex111apply(t, deriv.data, r[2]), r[3]), b) {
				t.Fatal("derived native restore")
			}
			t.Logf("pair=%s,%s raw_total=%d stored_stream_total=%d derived_total=%d extra_derivation_cpu=%s raw_sha=%x target_sha=%x", pair[0], pair[1], pc, sc, dc, deriv.duration, sha256.Sum256(a), sha256.Sum256(b))
		})
	}
}
