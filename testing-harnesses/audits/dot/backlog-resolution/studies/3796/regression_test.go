package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"sort"
	"testing"
)

type sparseInterior3656 struct {
	lo, hi  uint64
	pattern [4]byte
}

func coalesceAndroidFill3656(spans []androidSparseSpan) []androidSparseSpan {
	out := make([]androidSparseSpan, 0, len(spans))
	for _, x := range spans {
		if n := len(out); n > 0 && x.kind == 0xcac2 && out[n-1].kind == x.kind && out[n-1].end == x.start && out[n-1].fill == x.fill {
			out[n-1].end = x.end
		} else {
			out = append(out, x)
		}
	}
	return out
}
func stageSparseInteriors3656(w *VolumeWriter, spans []androidSparseSpan) (st VolumeCommitStats, mapped int64, calls int, err error) {
	geo := w.view.geo
	bs := geo.block()
	var interior []sparseInterior3656
	for _, x := range spans {
		if x.kind != 0xcac2 || x.fill == ([4]byte{}) {
			continue
		}
		lo, hi := (x.start+bs-1)/bs, x.end/bs
		if lo < hi {
			interior = append(interior, sparseInterior3656{uint64(lo), uint64(hi), x.fill})
			mapped += (hi - lo) * bs
		}
	}
	if len(interior) == 0 {
		return
	}
	k := w.s.newVolSink(256<<10, &st)
	defer k.abort()
	patterns := map[[4]byte][32]byte{}
	chunkLen := max(int64(64<<10), bs)
	for _, x := range interior {
		if _, ok := patterns[x.pattern]; !ok {
			body := bytes.Repeat(x.pattern[:], int(chunkLen/4))
			sum := sha256.Sum256(body)
			if err = k.put(sum, body, false); err != nil {
				return
			}
			patterns[x.pattern] = sum
		}
	}
	per := uint64(chunkLen / bs)
	type key struct {
		level   int
		pattern [4]byte
	}
	full := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, base uint64) (volChild, error) {
		calls++
		span := geo.span(level)
		end := base + span
		first := sort.Search(len(interior), func(i int) bool { return interior[i].hi > base })
		if first == len(interior) || interior[first].lo >= end {
			return volChild{}, nil
		}
		f := interior[first]
		covered := f.lo <= base && f.hi >= end
		fk := key{level, f.pattern}
		if covered {
			if v, ok := full[fk]; ok {
				return v, nil
			}
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		var n uint64
		if node.leaf {
			for _, x := range interior[first:] {
				if x.lo >= end {
					break
				}
				lo, hi := max(base, x.lo), min(end, x.hi)
				for pos := lo; pos < hi; {
					take := min(per, hi-pos)
					node.rows = volAppendRow(node.rows, volRow{start: pos - base, n: take, sum: patterns[x.pattern], clen: uint32(chunkLen), kind: volData, log: geo.blockLog})
					n += take
					pos += take
				}
			}
		} else {
			cs := geo.span(level - 1)
			for slot := 0; slot < geo.fan(); slot++ {
				x, e := build(level-1, base+uint64(slot)*cs)
				if e != nil {
					return volChild{}, e
				}
				if x.ref.n > 0 {
					node.kids = append(node.kids, volKid{slot: slot, volChild: x})
					n += x.data
				}
			}
		}
		if n == 0 {
			return volChild{}, nil
		}
		body := node.encode()
		ref := volRef{sum: sha256.Sum256(body), n: uint32(len(body)), level: uint8(level)}
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(ref.sum, body, true); e != nil {
			return volChild{}, e
		}
		result := volChild{ref: ref, data: n}
		if covered {
			if n != span {
				return volChild{}, errRepMismatch
			}
			full[fk] = result
		}
		return result, nil
	}
	level := 0
	for geo.span(level) < geo.blocks(w.size) {
		level++
	}
	root, e := build(level, 0)
	if e != nil {
		err = e
		return
	}
	if root.data*uint64(bs) != uint64(mapped) {
		err = errRepMismatch
		return
	}
	if err = k.flush(); err != nil {
		return
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return
}

type periodRun3679 struct {
	lo, hi, phase uint64
	sum           [32]byte
	clen          uint32
	kind          uint8
}

func periodSummary3690(geo volGeo, root volRef, read func(volRef) (*volNode, error), nodeBudget, rowBudget int) ([]periodRun3679, int, error) {
	type cached struct {
		runs       []periodRun3679
		data, zero uint64
	}
	memo := map[volRef]cached{}
	reads, total := 0, 0
	add := func(out []periodRun3679, x periodRun3679) ([]periodRun3679, error) {
		if x.lo >= x.hi {
			return out, fmt.Errorf("empty extent")
		}
		if len(out) > 0 {
			last := &out[len(out)-1]
			if x.lo < last.hi {
				return nil, fmt.Errorf("overlap")
			}
			if x.lo == last.hi && x.kind == last.kind && (x.kind != volData || x.sum == last.sum && x.clen == last.clen && (last.phase+last.hi-last.lo)%uint64(last.clen) == x.phase) {
				last.hi = x.hi
				return out, nil
			}
		}
		if len(out) >= rowBudget {
			return nil, fmt.Errorf("row budget")
		}
		return append(out, x), nil
	}
	var walk func(volRef) (cached, error)
	walk = func(ref volRef) (cached, error) {
		if ref.n == 0 {
			return cached{}, nil
		}
		if c, ok := memo[ref]; ok {
			return c, nil
		}
		if reads >= nodeBudget {
			return cached{}, fmt.Errorf("node budget")
		}
		reads++
		n, e := read(ref)
		if e != nil {
			return cached{}, e
		}
		if n.base.n != 0 || n.geo != geo || n.level != int(ref.level) {
			return cached{}, fmt.Errorf("unresolved or incompatible map node")
		}

		var out cached
		if n.leaf {
			for _, r := range n.rows {
				lo, hi := r.start*uint64(geo.block()), r.end()*uint64(geo.block())
				if r.kind == volData {
					out.data += r.n
					k := uint64(r.bytes())
					if k > 0 {
						out.runs, e = add(out.runs, periodRun3679{lo: lo, hi: lo + k, phase: uint64(r.off), sum: r.sum, clen: r.clen, kind: volData})
						if e != nil {
							return cached{}, e
						}
					}
					if lo+k < hi {
						out.runs, e = add(out.runs, periodRun3679{lo: lo + k, hi: hi, kind: volZero})
						if e != nil {
							return cached{}, e
						}
					}
				} else if r.kind == volZero {
					out.zero += r.n
					out.runs, e = add(out.runs, periodRun3679{lo: lo, hi: hi, kind: volZero})
					if e != nil {
						return cached{}, e
					}
				}
			}
		} else {
			span := geo.span(n.level-1) * uint64(geo.block())
			for _, kid := range n.kids {
				c, e := walk(kid.ref)
				if e != nil {
					return cached{}, e
				}
				if c.data != kid.data || c.zero != kid.zero {
					return cached{}, fmt.Errorf("child counts")
				}
				out.data += c.data
				out.zero += c.zero
				off := uint64(kid.slot) * span
				for _, r := range c.runs {
					r.lo += off
					r.hi += off
					out.runs, e = add(out.runs, r)
					if e != nil {
						return cached{}, e
					}
				}
			}
		}
		if len(out.runs) > rowBudget-total {
			return cached{}, fmt.Errorf("summary total rows")
		}
		total += len(out.runs)
		memo[ref] = out
		return out, nil
	}
	out, e := walk(root)
	return out.runs, reads, e
}

func mergePeriodOverlay3681(base []periodRun3679, overlay []volRow, geo volGeo, limit int) ([]periodRun3679, error) {
	var out []periodRun3679
	add := func(x periodRun3679) error {
		if x.lo >= x.hi {
			return nil
		}
		if len(out) > 0 {
			p := &out[len(out)-1]
			if x.lo < p.hi {
				return fmt.Errorf("period overlap")
			}
			if x.lo == p.hi && p.kind == x.kind && (x.kind != volData || p.sum == x.sum && p.clen == x.clen && (p.phase+p.hi-p.lo)%uint64(p.clen) == x.phase) {
				p.hi = x.hi
				return nil
			}
		}
		if len(out) >= limit {
			return fmt.Errorf("period row limit")
		}
		out = append(out, x)
		return nil
	}
	clip := func(x periodRun3679, lo, hi uint64) periodRun3679 {
		if x.kind == volData {
			x.phase = (x.phase + lo - x.lo) % uint64(x.clen)
		}
		x.lo, x.hi = lo, hi
		return x
	}
	i := 0
	var cur periodRun3679
	has := false
	next := func() {
		if i < len(base) {
			cur = base[i]
			i++
			has = true
		} else {
			has = false
		}
	}
	next()
	bs := uint64(geo.block())
	var previous uint64
	for j, r := range overlay {
		lo, hi := r.start*bs, r.end()*bs
		if lo >= hi || j > 0 && lo < previous {
			return nil, fmt.Errorf("overlay order")
		}
		previous = hi
		for has && cur.hi <= lo {
			if e := add(cur); e != nil {
				return nil, e
			}
			next()
		}
		if has && cur.lo < lo {
			if e := add(clip(cur, cur.lo, lo)); e != nil {
				return nil, e
			}
			cur = clip(cur, lo, cur.hi)
		}
		for has && cur.hi <= hi {
			next()
		}
		if has && cur.lo < hi {
			cur = clip(cur, hi, cur.hi)
		}
		if r.kind == volData {
			k := uint64(r.bytes())
			if k > 0 {
				if e := add(periodRun3679{lo: lo, hi: lo + k, phase: uint64(r.off), sum: r.sum, clen: r.clen, kind: volData}); e != nil {
					return nil, e
				}
			}
			if lo+k < hi {
				if e := add(periodRun3679{lo: lo + k, hi: hi, kind: volZero}); e != nil {
					return nil, e
				}
			}
		} else if r.kind == volZero {
			if e := add(periodRun3679{lo: lo, hi: hi, kind: volZero}); e != nil {
				return nil, e
			}
		} else if r.kind != volHole {
			return nil, fmt.Errorf("unknown overlay")
		}
	}
	for has {
		if e := add(cur); e != nil {
			return nil, e
		}
		next()
	}
	return out, nil
}

func (r *VolumeReader) writeAndroidSparsePeriod3690(ctx context.Context, w io.Writer, block uint32, checksum bool, memoLimit int, periods []periodRun3679) (res AndroidSparseWriteResult, err error) {
	if r == nil || w == nil || ctx == nil || block < 4 || block%4 != 0 || uint64(block) > uint64(math.MaxUint32)-12 || memoLimit < 0 {
		return res, androidSparseBad("writer geometry")
	}
	size := r.Size()
	bs := int64(block)
	if size < 0 || size%bs != 0 || uint64(size/bs) > math.MaxUint32 {
		return res, androidSparseBad("writer volume extent")
	}
	res.LogicalBytes = size
	res.FullCRC = checksum
	total := size / bs
	maxRaw := (int64(math.MaxUint32) - 12) / bs
	scratch := make([]byte, min(int64(64<<10), bs))
	scan := func(withCRC bool, visit func(androidSparseWriteRun) error) error {
		at := int64(0)
		var run androidSparseWriteRun
		flush := func() error {
			if run.blocks == 0 {
				return nil
			}
			e := visit(run)
			run = androidSparseWriteRun{}
			return e
		}
		add := func(k uint16, pat [4]byte, n int64) error {
			for n > 0 {
				capBlocks := int64(math.MaxUint32)
				if k == 0xcac1 {
					capBlocks = maxRaw
				}
				if run.blocks > 0 && (run.kind != k || run.pat != pat || run.blocks == capBlocks) {
					if e := flush(); e != nil {
						return e
					}
				}
				if run.blocks == 0 {
					run = androidSparseWriteRun{kind: k, pat: pat, start: at}
				}
				take := min(n, capBlocks-run.blocks)
				run.blocks += take
				at += take
				n -= take
			}
			return nil
		}
		zero := func(n int64) error {
			if n <= 0 {
				return nil
			}
			if e := ctx.Err(); e != nil {
				return e
			}
			if withCRC {
				res.CRC32 = androidSparseRepeatCRC(res.CRC32, [4]byte{}, uint64(n*bs/4))
			}
			return add(0xcac3, [4]byte{}, n)
		}
		type pattern struct {
			pat     [4]byte
			uniform bool
		}
		type patternKey struct {
			sum  [32]byte
			clen uint32
		}
		cached := map[patternKey]pattern{}
		i := 0
		for at < total {
			if e := ctx.Err(); e != nil {
				return e
			}
			off := uint64(at * bs)
			for i < len(periods) && periods[i].hi <= off {
				i++
			}
			if i == len(periods) {
				if e := zero(total - at); e != nil {
					return e
				}
				break
			}
			x := periods[i]
			if x.lo > off && x.lo-off >= uint64(bs) {
				if e := zero(int64((x.lo - off) / uint64(bs))); e != nil {
					return e
				}
				continue
			}
			if x.lo <= off && x.hi-off >= uint64(bs) {
				n := int64((x.hi - off) / uint64(bs))
				if x.kind == volZero {
					if e := zero(n); e != nil {
						return e
					}
					continue
				}
				if x.kind == volData && x.clen >= 4 && x.clen%4 == 0 {
					key := patternKey{x.sum, x.clen}
					p, ok := cached[key]
					if !ok {
						body, e := r.s.casRead(x.sum)
						if e != nil {
							return e
						}
						if len(body) != int(x.clen) || sha256.Sum256(body) != x.sum {
							return errRepCorrupt
						}
						res.SourceReadBytes += int64(len(body))
						p.uniform = true
						copy(p.pat[:], body[:4])
						for off := 4; off < len(body); off += 4 {
							if !bytes.Equal(body[off:off+4], p.pat[:]) {
								p.uniform = false
								break
							}
						}
						cached[key] = p
					}
					if p.uniform {
						phase := int((x.phase + off - x.lo) % 4)
						pat := [4]byte{p.pat[phase], p.pat[(phase+1)%4], p.pat[(phase+2)%4], p.pat[(phase+3)%4]}
						if pat == ([4]byte{}) {
							if e := zero(n); e != nil {
								return e
							}
							continue
						}
						if withCRC {
							res.CRC32 = androidSparseRepeatCRC(res.CRC32, pat, uint64(n*bs/4))
						}
						if e := add(0xcac2, pat, n); e != nil {
							return e
						}
						continue
					}
				}
			}
			// Any mixed or partial output block uses the original exact physical read.
			var pat [4]byte
			uniform := true
			for n := int64(0); n < bs; {
				q := scratch[:min(int64(len(scratch)), bs-n)]
				k, e := r.ReadAt(q, int64(off)+n)
				if e != nil || k != len(q) {
					if e == nil {
						e = io.ErrUnexpectedEOF
					}
					return e
				}
				res.SourceReadBytes += int64(k)
				if n == 0 {
					copy(pat[:], q[:4])
				}
				if uniform {
					for j := 0; j < len(q); j += 4 {
						if binary.LittleEndian.Uint32(q[j:]) != binary.LittleEndian.Uint32(pat[:]) {
							uniform = false
							break
						}
					}
				}
				if withCRC {
					res.CRC32 = crc32.Update(res.CRC32, crc32.IEEETable, q)
				}
				n += int64(len(q))
			}
			k := uint16(0xcac1)
			if uniform {
				if pat == ([4]byte{}) {
					k = 0xcac3
				} else {
					k = 0xcac2
				}
			} else {
				pat = [4]byte{}
			}
			if e := add(k, pat, 1); e != nil {
				return e
			}
		}
		if e := zero(total - at); e != nil {
			return e
		}
		return flush()
	}
	var memo []androidSparseWriteRun
	var count uint64
	retained := true
	if err = scan(checksum, func(q androidSparseWriteRun) error {
		count++
		if count > math.MaxUint32 {
			return androidSparseBad("writer chunk count")
		}
		n := q.blocks * bs
		switch q.kind {
		case 0xcac1:
			res.RawBytes += n
		case 0xcac2:
			res.FillBytes += n
		case 0xcac3:
			res.ZeroBytes += n
		}
		if retained {
			if len(memo) < memoLimit {
				memo = append(memo, q)
			} else {
				retained = false
				memo = nil
			}
		}
		return nil
	}); err != nil {
		return res, err
	}
	if checksum {
		count++
	}
	if count > math.MaxUint32 {
		return res, androidSparseBad("writer CRC chunk count")
	}
	res.Chunks = uint32(count)
	output := func(p []byte) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		n, e := w.Write(p)
		res.WireBytes += int64(n)
		if e != nil {
			return e
		}
		if n != len(p) {
			return io.ErrShortWrite
		}
		return nil
	}
	var h [28]byte
	binary.LittleEndian.PutUint32(h[:], 0xed26ff3a)
	binary.LittleEndian.PutUint16(h[4:], 1)
	binary.LittleEndian.PutUint16(h[8:], 28)
	binary.LittleEndian.PutUint16(h[10:], 12)
	binary.LittleEndian.PutUint32(h[12:], block)
	binary.LittleEndian.PutUint32(h[16:], uint32(total))
	binary.LittleEndian.PutUint32(h[20:], res.Chunks)
	if err = output(h[:]); err != nil {
		return res, err
	}
	var written uint64
	emit := func(q androidSparseWriteRun) error {
		var h [12]byte
		binary.LittleEndian.PutUint16(h[:], q.kind)
		binary.LittleEndian.PutUint32(h[4:], uint32(q.blocks))
		wire := int64(12)
		if q.kind == 0xcac1 {
			wire += q.blocks * bs
		} else if q.kind == 0xcac2 {
			wire += 4
		}
		binary.LittleEndian.PutUint32(h[8:], uint32(wire))
		if e := output(h[:]); e != nil {
			return e
		}
		written++
		if q.kind == 0xcac2 {
			return output(q.pat[:])
		}
		if q.kind != 0xcac1 {
			return nil
		}
		off, remain := q.start*bs, q.blocks*bs
		for remain > 0 {
			if e := ctx.Err(); e != nil {
				return e
			}
			p := scratch[:min(remain, int64(len(scratch)))]
			n, e := r.ReadAt(p, off)
			if e != nil || n != len(p) {
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				return e
			}
			res.SourceReadBytes += int64(n)
			if e = output(p); e != nil {
				return e
			}
			off += int64(n)
			remain -= int64(n)
		}
		return nil
	}
	if retained {
		for _, q := range memo {
			if err = emit(q); err != nil {
				return res, err
			}
		}
	} else {
		res.Rescanned = true
		if err = scan(false, emit); err != nil {
			return res, err
		}
	}
	if checksum {
		written++
	}
	if written != count {
		return res, androidSparseBad("writer replay count")
	}
	if checksum {
		var tail [16]byte
		binary.LittleEndian.PutUint16(tail[:], 0xcac4)
		binary.LittleEndian.PutUint32(tail[8:], 16)
		binary.LittleEndian.PutUint32(tail[12:], res.CRC32)
		if err = output(tail[:]); err != nil {
			return res, err
		}
	}
	return res, nil
}
func TestBacklogNativePeriodicSparseExport3746(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path   string
		WireSHA      string `json:"wire_sha"`
		ExpectedSHA  string `json:"expected_full_sha"`
		ExternalFull bool   `json:"external_full"`
		Logical      int64
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	type crcRow struct {
		Name, WireSHA string
		Wire          string `json:"wire_sha"`
		Logical       int64
		FullCRC       bool   `json:"full_crc"`
		Expanded      uint32 `json:"expanded_crc32"`
	}
	var crcRows []crcRow
	cb, e := os.ReadFile("/tmp/zs-resume/studies/3746/out/oracle.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(cb, &crcRows); e != nil {
		t.Fatal(e)
	}
	byName := map[string]crcRow{}
	for _, q := range crcRows {
		byName[q.Name] = q
	}
	for _, p := range rows {
		for _, bs := range []int{4096, 65536} {
			t.Run(fmt.Sprintf("%s-%d", p.Name, bs), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				wire, e := os.ReadFile(p.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
					t.Fatal("actual source wire")
				}
				oracle, e := OpenAndroidSparse(bytes.NewReader(wire), int64(len(wire)), 0, int64(len(wire)))
				must(e)
				expected, ok := byName[p.Name]
				if !ok || expected.Wire != p.WireSHA || expected.Logical != p.Logical || oracle.fullCRC != expected.FullCRC {
					t.Fatal("exact actual source receipt", expected, oracle.fullCRC)
				}
				spans := coalesceAndroidFill3656(oracle.spans)
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{Block: bs})
				must(e)
				defer w.Close()
				func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3656(w, spans); must(e) }()
				for _, sp := range spans {
					if sp.kind == 0xcac1 {
						for off := sp.start; off < sp.end; {
							n := min(int64(1<<20), sp.end-off)
							b := make([]byte, n)
							m, e := oracle.ReadAt(b, off)
							must(e)
							if m != len(b) {
								t.Fatal("short oracle")
							}
							m, e = w.WriteAt(b, off)
							must(e)
							if m != len(b) {
								t.Fatal("short write")
							}
							off += n
						}
					} else if sp.kind == 0xcac2 && sp.fill != ([4]byte{}) {
						lo, hi := (sp.start+int64(bs)-1)/int64(bs)*int64(bs), sp.end/int64(bs)*int64(bs)
						parts := [][2]int64{{sp.start, sp.end}}
						if lo < hi {
							parts = [][2]int64{{sp.start, lo}, {hi, sp.end}}
						}
						for _, q := range parts {
							if q[0] < q[1] {
								b := bytes.Repeat(sp.fill[:], int((q[1]-q[0])/4))
								n, e := w.WriteAt(b, q[0])
								must(e)
								if n != len(b) {
									t.Fatal("partial write")
								}
							}
						}
					}
				}
				var r *VolumeReader
				if p.ExternalFull {
					root, e := w.Commit()
					must(e)
					must(w.Close())
					r, e = s.VolumeOpenReader(root.Volume, root.Gen)
					must(e)
					defer r.Close()
				} else {
					w.mu.Lock()
					e = w.flush()
					w.mu.Unlock()
					must(e)
					view := w.view
					view.runs = append(append([][]volRow(nil), view.runs...), w.pend)
					root := &VolumeRoot{Volume: w.vol, Gen: 1, Size: p.Logical, geo: view.geo, tree: view.tree.ref, Data: view.tree.data, Zero: view.tree.zero}
					r = &VolumeReader{s: s, root: root, view: view}
				}
				var periods []periodRun3679
				func() {
					defer s.beginRead()()
					periods, _, e = periodSummary3690(r.root.geo, r.view.tree.ref, r.view.node, 4096, 1<<14)
					must(e)
				}()
				for _, run := range r.view.runs {
					periods, e = mergePeriodOverlay3681(periods, run, r.root.geo, 1<<14)
					must(e)
				}
				var out bytes.Buffer
				res, e := r.WriteAndroidSparse(context.Background(), &out, 4096, true)
				must(e)
                var reference bytes.Buffer
                _,e=r.writeAndroidSparsePeriod3690(context.Background(),&reference,4096,true,32768,periods);must(e)
                if !bytes.Equal(reference.Bytes(),out.Bytes()){t.Fatal("native periodic wire differs from independent reference")}
                if res.CRC32 != expected.Expanded || res.LogicalBytes != p.Logical || res.WireBytes != int64(out.Len()) {
					t.Fatal("exact sparse CRC/output", res)
				}
				parsed, e := OpenAndroidSparse(bytes.NewReader(out.Bytes()), int64(out.Len()), 0, int64(out.Len()))
				must(e)
				if !parsed.fullCRC || parsed.logical != p.Logical {
					t.Fatal("exact output parse")
				}
				for _, sp := range spans {
					for _, at := range []int64{max(0, sp.start-13), sp.start, max(sp.start, sp.end-13)} {
						if at >= p.Logical {
							continue
						}
						n := min(int64(8193), p.Logical-at)
						a, b := make([]byte, n), make([]byte, n)
						m, e := parsed.ReadAt(a, at)
						if e != nil && e != io.EOF {
							t.Fatal(e)
						}
						k, e := oracle.ReadAt(b, at)
						if e != nil && e != io.EOF {
							t.Fatal(e)
						}
						if m != len(a) || k != len(b) || !bytes.Equal(a, b) {
							t.Fatal("actual selected source", at)
						}
					}
				}
				if p.ExternalFull {
					var stock, again bytes.Buffer
					st, e := r.writeAndroidSparseStock3796(context.Background(), &stock, 4096, true, 32768)
					must(e)
					if !bytes.Equal(stock.Bytes(), out.Bytes()) || st.RawBytes != res.RawBytes || st.FillBytes != res.FillBytes || st.ZeroBytes != res.ZeroBytes || st.CRC32 != res.CRC32 {
						t.Fatal("actual incumbent sparse wire differs", st, res)
					}
					if res.SourceReadBytes >= st.SourceReadBytes/4 {t.Fatal("periodic native admission did not reduce exact data reads",res.SourceReadBytes,st.SourceReadBytes)}
 q, e := r.writeAndroidSparse(context.Background(), &again, 4096, true, 0)
					must(e)
					if !q.Rescanned || !bytes.Equal(again.Bytes(), out.Bytes()) {
						t.Fatal("reference deterministic rescan")
					}
					h := sha256.New()
					_, e = io.Copy(h, io.NewSectionReader(parsed, 0, p.Logical))
					must(e)
					if fmt.Sprintf("%x", h.Sum(nil)) != p.ExpectedSHA {
						t.Fatal("complete external source SHA")
					}
					t.Logf("actual medium exact stock wire=%d stock logical data reads=%d reference physical-record+raw reads=%d", out.Len(), st.SourceReadBytes, res.SourceReadBytes)
				} else {
					if res.SourceReadBytes > 4<<20 || out.Len() > 4<<20 {
						t.Fatal("actual giant expanded unexpectedly", res)
					}
					t.Logf("actual giant uncommitted complete sparse wire=%d CRC=%08x selected exact physical-record+raw reads=%d periods=%d", out.Len(), res.CRC32, res.SourceReadBytes, len(periods))
				}
			})
		}
	}
}
