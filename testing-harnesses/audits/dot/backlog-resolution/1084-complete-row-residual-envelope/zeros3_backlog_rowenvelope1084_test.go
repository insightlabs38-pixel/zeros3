package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func rowEnvelope1084(body, z []byte) (stock, candidate []byte, sel int, e error) {
	s, ok := pro1022Parse(z, len(body))
	if !ok {
		return nil, nil, 0, fmt.Errorf("shape")
	}
	cols := make([][]byte, len(s.widths))
	encoded := make([][]byte, len(cols))
	rest := s.data
	fieldoff := 0
	for i, c := range s.widths {
		w := 1 << c
		l, k := binary.Uvarint(rest)
		if k <= 0 {
			return nil, nil, 0, fmt.Errorf("column")
		}
		n := int(l)
		if n == 0 {
			n = s.n * w
		}
		if n > len(rest)-k {
			return nil, nil, 0, fmt.Errorf("column length")
		}
		encoded[i] = rest[:k+n]
		rest = rest[k+n:]
		cols[i] = make([]byte, s.n*w)
		for j := range s.n {
			at := s.start + j*s.row + fieldoff
			copy(cols[i][j*w:j*w+w], body[at:at+w])
		}
		fieldoff += w
	}
	if len(rest) != 0 || len(cols) > 64 {
		return nil, nil, 0, fmt.Errorf("shape limits")
	}
	whole := sha256.Sum256(body)
	head := append([]byte("RE41"), whole[:]...)
	head = binary.LittleEndian.AppendUint32(head, uint32(len(body)))
	stock = append(append(append([]byte{}, head...), 0), z...)
	selectors := bytes.Repeat([]byte{255}, len(cols))
	var rx rxEncoder
	parts := make([][]byte, len(cols))
	for i, c := range s.widths {
		w := 1 << c
		parts[i] = encoded[i]
		first, last := -1, -1
		for j := 0; j < i; j++ {
			if s.widths[j] == c {
				if first < 0 {
					first = j
				}
				last = j
			}
		}
		if last < 0 {
			continue
		}
		refs := []int{last}
		if first != last {
			refs = append(refs, first)
		}
		var ranked []shortSpec1041
		for _, j := range refs {
			for mode := 0; mode < 3; mode++ {
				ranked = append(ranked, shortSpec1041{j, mode, score1041(cols[i], cols[j], w, mode)})
			}
		}
		sort.SliceStable(ranked, func(a, b int) bool { return ranked[a].score < ranked[b].score })
		for _, x := range ranked[:min(2, len(ranked))] {
			r := residual1030(cols[i], cols[x.ref], w, x.mode, false)
			rx.col = r
			shape := rx.refine(rxField{w: w, be: x.mode == 2})
			p := rx.nx.encode(nil, r, shape)
			n := len(p)
			if n == 0 || n >= len(r) {
				p = r
				n = 0
			}
			wire := append(binary.AppendUvarint(nil, uint64(n)), p...)
			if len(wire) < len(parts[i]) {
				parts[i] = wire
				selectors[i] = byte(x.mode<<6 | x.ref)
			}
		}
		if selectors[i] != 255 {
			sel++
		}
	}
	candidate = append(append(append([]byte{}, head...), 1), z[:len(z)-len(s.data)]...)
	candidate = append(candidate, selectors...)
	for _, r := range parts {
		candidate = append(candidate, r...)
	}
	if len(candidate) >= len(stock) {
		return stock, stock, 0, nil
	}
	return stock, candidate, sel, nil
}
func rowDecode1084(b []byte) (out []byte, e error) {
	if len(b) < 41 || string(b[:4]) != "RE41" {
		return nil, fmt.Errorf("frame")
	}
	sum := [32]byte(b[4:36])
	n := int(binary.LittleEndian.Uint32(b[36:40]))
	if n <= 0 || n > 1<<20 {
		return nil, fmt.Errorf("size")
	}
	out = make([]byte, n)
	mode := b[40]
	z := b[41:]
	if mode == 0 {
		if !tbDecode(out, z) {
			return nil, fmt.Errorf("stock decode")
		}
	} else if mode == 1 {
		s, ok := pro1022Parse(z, n)
		if !ok || len(s.widths) > 64 {
			return nil, fmt.Errorf("shape")
		}
		// Prefix bytes retained from native layout: tag + three varints + widths + original leading/trailing edges.
		prefix := z[:len(z)-len(s.data)]
		edge := n - s.n*s.row
		copy(out, prefix[len(prefix)-edge:len(prefix)-edge+s.start])
		tail := edge - s.start
		copy(out[len(out)-tail:], prefix[len(prefix)-tail:])
		if len(s.data) < len(s.widths) {
			return nil, fmt.Errorf("selector")
		}
		flags, rest := s.data[:len(s.widths)], s.data[len(s.widths):]
		cols := make([][]byte, len(s.widths))
		at := 0
		for i, c := range s.widths {
			w := 1 << c
			l, k := binary.Uvarint(rest)
			if k <= 0 {
				return nil, fmt.Errorf("column")
			}
			sz := int(l)
			if sz == 0 {
				sz = s.n * w
			}
			if sz > len(rest)-k {
				return nil, fmt.Errorf("column length")
			}
			col := make([]byte, s.n*w)
			if l == 0 {
				copy(col, rest[k:k+sz])
			} else if !nxDecode(col, rest[k:k+sz]) {
				return nil, fmt.Errorf("numeric")
			}
			rest = rest[k+sz:]
			if f := flags[i]; f != 255 {
				ref, mode := int(f&63), int(f>>6)
				if ref >= i || mode > 2 || len(cols[ref]) != len(col) {
					return nil, fmt.Errorf("ref")
				}
				col = residual1030(col, cols[ref], w, mode, true)
			}
			cols[i] = col
			for j := range s.n {
				off := s.start + j*s.row + at
				copy(out[off:off+w], col[j*w:j*w+w])
			}
			at += w
		}
		if len(rest) != 0 {
			return nil, fmt.Errorf("trailing column bytes")
		}
	} else {
		return nil, fmt.Errorf("mode")
	}
	if sha256.Sum256(out) != sum {
		return nil, fmt.Errorf("whole original")
	}
	return out, nil
}
func TestBacklogRowEnvelope1084(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1084_ROOT")
	files := []string{"rows122/fixtures/pdal-liblas-test-real-dev-28.bin", "rows122/fixtures/pdal-autzen-real-dev-34.bin", "rows122/fixtures/pdal-liblas-test-real-hold-28.bin", "rows122/fixtures/pdal-autzen-real-hold-34.bin", "rows122/fixtures/pdal-color-control-34.bin", "rowpredict1030-study/corpus/hlsp_tess-data-alerts_tess_phot_00025155310-s01_tess_v1_lc.fits", "rowpredict1030-study/corpus/kplr010666592-2009131110544_slc.fits"}
	comp := newPackCompressor()
	comp.static, comp.num, comp.tab = true, true, true
	for _, f := range files {
		raw, e := os.ReadFile(filepath.Join(root, f))
		if e != nil {
			t.Fatal(e)
		}
		var arms [2][][]byte
		expected := map[[32]byte][]byte{}
		var count, chosen, fields int
		var decode [2]time.Duration
		var encoder time.Duration
		trials := 6
		if len(raw) < 65536 {
			trials = 1
		}
		for q := range trials {
			at := q * (len(raw) - min(65536, len(raw))) / max(1, trials-1)
			body := raw[at : at+min(65536, len(raw)-at)]
			z, codec := comp.encodeAlone(body)
			z = bytes.Clone(z)
			if codec != packCodecTable || z[0] != tbRows {
				continue
			}
			count++
			start := time.Now()
			a, b, sel, e := rowEnvelope1084(body, z)
			encoder += time.Since(start)
			if e != nil {
				t.Fatal(e)
			}
			if sel > 0 {
				chosen++
				fields += sel
			}
			for i, env := range [][]byte{a, b} {
				arms[i] = append(arms[i], env)
				expected[sha256.Sum256(env)] = body
				for j := 0; j < 5; j++ {
					start = time.Now()
					out, e := rowDecode1084(env)
					decode[i] += time.Since(start)
					if e != nil || !bytes.Equal(out, body) {
						t.Fatal("complete envelope", f, q, e)
					}
				}
			}
		}
		if count == 0 {
			continue
		}
		var phys [2]int64
		var logical [2]int
		for i, arm := range arms {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var batch []compactCandidate
			data := map[[32]byte][]byte{}
			for _, env := range arm {
				id := sha256.Sum256(env)
				if _, ok := data[id]; ok {
					continue
				}
				data[id] = env
				batch = append(batch, compactCandidate{sum: id, size: int64(len(env))})
				logical[i] += len(env)
			}
			p, entries, e := s.stagePack(tierWarm, batch, func(k [32]byte) ([]byte, error) { return data[k], nil }, func(_ compactCandidate, e error) error { return e }, nil)
			if e != nil {
				t.Fatal(e)
			}
			fi, e := os.Stat(p)
			if e != nil {
				t.Fatal(e)
			}
			phys[i] = fi.Size()
			n := 0
			_, _, e = verifyPackFileWhile(p, func(r packEntry, b, stored []byte) bool {
				out, e := rowDecode1084(b)
				if e != nil || !bytes.Equal(out, expected[r.sha]) {
					t.Error("persisted complete envelope", e)
					return false
				}
				n++
				return true
			})
			if e != nil || n != len(entries) || n != len(batch) {
				t.Fatal("native outer pack", e, n, len(batch))
			}
			s.Close()
		}
		t.Logf("rowenvelope1084 fixture=%s records=%d chosen=%d fields=%d nested_bytes=%v actual_raw_pack_bytes=%v encode_extra_ns=%d decode_ns=%v", f, count, chosen, fields, logical, phys, encoder.Nanoseconds(), [2]int64{decode[0].Nanoseconds(), decode[1].Nanoseconds()})
	}
}
