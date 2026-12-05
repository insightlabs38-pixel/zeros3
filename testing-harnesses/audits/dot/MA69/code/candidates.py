from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
for mode in sys.argv[3].split(','):
 if mode=='stage':
  r('''	digest := sha256.New()
	if _, err := io.MultiWriter(f, digest).Write(append(data, ut...)); err != nil {
		return nil, err
	}
	members, err := b.codecTable(t.marshal())''','''	digest := sha256.New()
	out := io.MultiWriter(f, digest)
	for _, part := range [][]byte{data, ut} {
		if _, err := out.Write(part); err != nil {
			return nil, err
		}
	}
	members, err := b.codecTable(t.marshal())''')
 elif mode=='clip':
  r('''		base := max(0, p-exeLookBack)
		buf := make([]byte, q-base)
		if err := repReadFullAt(body, buf, r.off+base); err != nil {
			return err
		}
		if err := t.exeRestore(ri, buf, base, p, q); err != nil {''','''		base := max(0, p-exeLookBack)
		end := min(q, hi)
		// The longest candidate has a one-byte ModRM slot prefix, followed
		// by a four-byte displacement and four immediate bytes.
		limit := min(q, end+8)
		buf := make([]byte, limit-base)
		if err := repReadFullAt(body, buf, r.off+base); err != nil {
			return err
		}
		if err := t.exeRestore(ri, buf, base, p, end); err != nil {''')
 elif mode=='ptrs':
  r('''		if _, clash := t.units[uint32(w)]; clash && w&^0xffffffff == exeTag {
			if len(t.except) >= exeMaxExceptions {
				return fmt.Errorf("%w: too many exceptions", errExe)
			}
			t.except[r.off+int64(o)] = true
		}''','''		if w&^0xffffffff == exeTag {
			if _, clash := t.units[uint32(w)]; clash {
				if len(t.except) >= exeMaxExceptions {
					return fmt.Errorf("%w: too many exceptions", errExe)
				}
				t.except[r.off+int64(o)] = true
			}
		}''')
 elif mode=='unique':
  r('''	byVA := map[uint64]bool{}
	for _, u := range us {''','''	for _, u := range us {''')
  r('''	return slices.DeleteFunc(us, func(u exeUnit) bool {
		if bad[u.hash] || byVA[u.va] {
			return true // a second name at one address keeps the first only
		}
		byVA[u.va] = true
		return false
	})''','''	out := us[:0]
	for _, u := range us {
		if bad[u.hash] || len(out) > 0 && out[len(out)-1].va == u.va {
			continue
		}
		out = append(out, u)
	}
	return out''')
 elif mode=='unitload':
  r('''func exeParseUnits(b []byte) ([]exeUnit, map[uint32]uint64, error) {
	n, k := binary.Uvarint(b)''','''func exeParseUnits(b []byte) ([]exeUnit, map[uint32]uint64, error) {
	return exeParseUnitMode(b, true)
}

func exeParseUnitMode(b []byte, list bool) ([]exeUnit, map[uint32]uint64, error) {
	n, k := binary.Uvarint(b)''')
  r('''	units := make([]exeUnit, 0, n)
	m := make(map[uint32]uint64, n)''','''	var units []exeUnit
	if list {
		units = make([]exeUnit, 0, n)
	}
	m := make(map[uint32]uint64, n)''')
  r('''		m[h] = va
		units = append(units, exeUnit{va, h})''','''		m[h] = va
		if list {
			units = append(units, exeUnit{va, h})
		}''')
  r('''	if t.hashes, t.units, err = exeParseUnits(ub); err != nil {''','''	if _, t.units, err = exeParseUnitMode(ub, false); err != nil {''')
 elif mode=='restart':
  r('''		var spans [][2]int64 // rewritten instructions, region indexes [candidate, slot end)''','''		rs := exeRestartRuns{out: make([]uint16, (r.size+exeBlock-1)/exeBlock)}''')
  r('''				spans = append(spans, [2]int64{i, slot + 4})''','''				rs.add(i, slot+4)''')
  r('''		t.restart = append(t.restart, exeRestarts(spans, r.size))''','''		rs.flush()
		t.restart = append(t.restart, rs.out)''')
  r('''// exeRestarts picks, per block, the first index at or after the block start where a decode may begin:''','''// exeRestartRuns merges the integer intervals that cannot serve as restarts.
type exeRestartRuns struct {
	out         []uint16
	from, until int64
}

func (q *exeRestartRuns) add(start, end int64) {
	a, b := start+1, end+exeLookBack
	if a > q.until {
		q.flush()
		q.from, q.until = a, b
	} else {
		q.until = max(q.until, b)
	}
}

func (q *exeRestartRuns) flush() {
	if q.until == 0 {
		return
	}
	// The original cursor consumes a disallowed run while finding its
	// first block's restart. Later boundaries within that run do not
	// rewind the span cursor, even when the first delta was saturated.
	k := (q.from+exeBlock-1)/exeBlock
	if k < int64(len(q.out)) && k*exeBlock < q.until {
		q.out[k] = uint16(min(q.until-k*exeBlock, 0xffff))
	}
}

// exeRestarts picks, per block, the first index at or after the block start where a decode may begin:''')
 elif mode=='halo':
  r('''		reg := slices.Clone(b[r.off : r.off+r.size]) // candidates are tested on original bytes, as the decoder sees them
		out := b[r.off : r.off+r.size]''','''		out := b[r.off : r.off+r.size]
		last := int64(-exeLookBack-4)
		var old [4]byte
		var halo [exeLookBack+2]byte''')
  r('''			slot, bias, ok := exeCandidate(reg, 0, i, r.size)
			if !ok {''','''			var slot int64
			var bias uint8
			var ok bool
			if i-exeLookBack < last+4 {
				// Candidate recognition looks behind at most five bytes, and
				// each rewrite advances at least five. Only the last replaced
				// slot can overlap the original bytes needed by this candidate.
				a, b := max(0, i-exeLookBack), min(r.size, i+2)
				copy(halo[:], out[a:b])
				if p, q := max(a, last), min(b, last+4); p < q {
					copy(halo[p-a:q-a], old[p-last:q-last])
				}
				slot, bias, ok = exeCandidate(halo[:b-a], a, i, r.size)
			} else {
				slot, bias, ok = exeCandidate(out, 0, i, r.size)
			}
			if !ok {''')
  r('''			raw := binary.LittleEndian.Uint32(reg[slot:])
			target := r.va''','''			raw := binary.LittleEndian.Uint32(out[slot:])
			target := r.va''')
  r('''				binary.LittleEndian.PutUint32(out[slot:], h)
''','''				binary.LittleEndian.PutUint32(old[:], raw)
				last = slot
				binary.LittleEndian.PutUint32(out[slot:], h)
''')
 elif mode=='scratch':
  r('''	end := off + n
	copyRaw := func(a, b int64) error {''','''	end := off + n
	var scratch []byte
	copyRaw := func(a, b int64) error {''')
  r('''			buf := make([]byte, k)
			if err := repReadFullAt(body, buf, a);''','''			buf := exeScratch(&scratch, k)
			if err := repReadFullAt(body, buf, a);''')
  r('''		if err := t.readRegion(ri, body, lo, hi, w); err != nil {''','''		if err := t.readRegionInto(ri, body, lo, hi, w, &scratch); err != nil {''')
  r('''func (t *exeTables) readRegion(ri int, body io.ReaderAt, lo, hi int64, w io.Writer) error {
	r := t.regions[ri]''','''func (t *exeTables) readRegion(ri int, body io.ReaderAt, lo, hi int64, w io.Writer) error {
	var scratch []byte
	return t.readRegionInto(ri, body, lo, hi, w, &scratch)
}

func exeScratch(b *[]byte, n int64) []byte {
	if int64(cap(*b)) < n {
		*b = make([]byte, n)
	}
	return (*b)[:n]
}

func (t *exeTables) readRegionInto(ri int, body io.ReaderAt, lo, hi int64, w io.Writer, scratch *[]byte) error {
	r := t.regions[ri]''')
  r('''			buf := make([]byte, whi-wlo)
			if err := repReadFullAt(body, buf, r.off+wlo);''','''			buf := exeScratch(scratch, whi-wlo)
			if err := repReadFullAt(body, buf, r.off+wlo);''')
  if 'buf := make([]byte, limit-base)' in s:
   r('''		buf := make([]byte, limit-base)
		if err := repReadFullAt(body, buf, r.off+base);''','''		buf := exeScratch(scratch, limit-base)
		if err := repReadFullAt(body, buf, r.off+base);''')
  else:
   r('''		buf := make([]byte, q-base)
		if err := repReadFullAt(body, buf, r.off+base);''','''		buf := exeScratch(scratch, q-base)
		if err := repReadFullAt(body, buf, r.off+base);''')
 elif mode=='prefix':
  r('''// encodeExe builds the normalized executable representation (top level of a canonical build only).''','''// exeHeaderCandidate rejects known unsupported machines before staging the body.
func exeHeaderCandidate(src io.ReaderAt, size int64) error {
	if size < 64 {
		return nil // let the ordinary parser keep its error classification
	}
	var h [64]byte
	if err := repReadFullAt(src, h[:], 0); err != nil {
		return err
	}
	switch {
	case string(h[:4]) == "\\x7fELF":
		if h[4] != 2 || h[5] != 1 || binary.LittleEndian.Uint16(h[18:]) != 62 {
			return fmt.Errorf("%w: %v: ELF class, data or machine", errRepUnsupported, errExe)
		}
	case string(h[:2]) == "MZ":
		pe := int64(binary.LittleEndian.Uint32(h[0x3c:]))
		if pe < 64 || pe+24 > size {
			return fmt.Errorf("%w: %v: PE signature or machine", errRepUnsupported, errExe)
		}
		var p [24]byte
		if err := repReadFullAt(src, p[:], pe); err != nil {
			return err
		}
		if string(p[:4]) != "PE\\x00\\x00" || binary.LittleEndian.Uint16(p[4:]) != 0x8664 {
			return fmt.Errorf("%w: %v: PE signature or machine", errRepUnsupported, errExe)
		}
	}
	return nil
}

// encodeExe builds the normalized executable representation (top level of a canonical build only).''')
  r('''	if size > 512<<20 {
		return nil, fmt.Errorf("%w: executable of %d bytes", errRepUnsupported, size)
	}
	data := make([]byte, size)''','''	if size > 512<<20 {
		return nil, fmt.Errorf("%w: executable of %d bytes", errRepUnsupported, size)
	}
	if err := exeHeaderCandidate(src, size); err != nil {
		return nil, err
	}
	data := make([]byte, size)''')
 elif mode!='stock':
  raise AssertionError(mode)
Path(sys.argv[2]).write_text(s)
