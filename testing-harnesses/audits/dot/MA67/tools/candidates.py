from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
for item in sys.argv[3].split(','):
 if item=='gzip':
  replace("""// m.phys) and header, and the stream rebuilt by inflating the container into a temporary file whose length
// and SHA-256 must equal the cached identity. Any mismatch, a chunk neither priced nor stored, or a damaged""","""// m.phys) and header, and the stream rebuilt by inflating the container and checking its length and SHA-256.
// When a graph node already has the same plaintext, it keeps its source. Any mismatch, a chunk neither
// priced nor stored, or a damaged""")
  replace('canon, err = g.s.canonInflate(nd.obj.man, e.SHA, e.Size)','''keep := true
	if u, ok := g.idx[e.SHA]; ok {
		un := g.nodes[u]
		keep = un.obj == nil || un.size != e.Size
	}
	canon, err = g.s.canonInflateMode(nd.obj.man, e.SHA, e.Size, keep)''')
  replace('''// canonInflate is the canonical stream of the single-member gzip container man, decoded into a temporary
// file and returned only when its length and SHA-256 are size and sha.
func (s *Store) canonInflate(man manifestV1, sha [32]byte, size int64) (*repCanon, error) {''','''// canonInflate returns a verified temporary copy of the canonical stream.
func (s *Store) canonInflate(man manifestV1, sha [32]byte, size int64) (*repCanon, error) {
	return s.canonInflateMode(man, sha, size, true)
}

// canonInflateMode verifies the single-member gzip container's canonical stream even when
// it does not need to preserve a second copy of the plaintext.
func (s *Store) canonInflateMode(man manifestV1, sha [32]byte, size int64, keep bool) (*repCanon, error) {''')
  replace('''	f, err := os.CreateTemp(filepath.Join(s.root, "tmp"), "rep-codec-*.tmp")
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	zr := flate.NewReader(io.NewSectionReader(ra, int64(len(header)), man.TotalLength-int64(len(header))-8))
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(zr, size+1))''','''	h := sha256.New()
	var f *os.File
	var dst io.Writer = h
	if keep {
		f, err = os.CreateTemp(filepath.Join(s.root, "tmp"), "rep-codec-*.tmp")
		if err != nil {
			return nil, err
		}
		dst = io.MultiWriter(f, h)
	}
	zr := flate.NewReader(io.NewSectionReader(ra, int64(len(header)), man.TotalLength-int64(len(header))-8))
	n, err := io.Copy(dst, io.LimitReader(zr, size+1))''')
  replace('''	if err != nil {
		repRemoveTemp(f)
		return nil, err
	}
	return &repCanon{SHA: sha, Size: size, File: f}, nil''','''	if err != nil {
		if f != nil {
			repRemoveTemp(f)
		}
		return nil, err
	}
	return &repCanon{SHA: sha, Size: size, File: f}, nil''')
 elif item=='range':
  replace('''	if j > i {
		last := &segs[j-1]
		plain = &zipAhead{ra: body, size: last.plain + last.plainLen} // never past what the range replays
	}''','''	if j > i && (j-i > 1 || segs[i].kind == zipSegDeflate) {
		last := &segs[j-1]
		limit := last.plain + last.plainLen
		if last.kind == zipSegStored {
			limit = last.plain + min(last.outLen, end-last.out)
		}
		plain = &zipAhead{ra: body, size: limit}
	}''')
  replace('''		if za, ok := plain.(*zipAhead); ok && batch > 0 && segs[lo].plain < za.size {
			var one [1]byte
			za.ReadAt(one[:], segs[lo].plain) // load the batch's span before its workers start
		}''','''		if za, ok := plain.(*zipAhead); ok && batch > 0 {
			first := &segs[lo]
			start := first.plain
			if first.kind == zipSegStored {
				start += max(0, off-first.out)
			}
			if start < za.size {
				var one [1]byte
				za.ReadAt(one[:], start) // load the batch's span before its workers start
			}
		}''')
 elif item=='directory':
  replace('''	cd := make([]byte, cdSize)
	if err := repReadFullAt(src, cd, cdOff); err != nil {
		return nil, 0, err
	}''','''	var cd []byte
	if start := cdOff - (size - tail); start >= 0 {
		cd = buf[start : start+cdSize]
	} else {
		cd = make([]byte, cdSize)
		if err := repReadFullAt(src, cd, cdOff); err != nil {
			return nil, 0, err
		}
	}''')
 elif item=='raw':
  replace('''		buf := make([]byte, to-cur)
		if err := repReadFullAt(src, buf, cur); err != nil {
			return err
		}
		table = append(binary.AppendUvarint(append(table, zipSegRaw), uint64(len(buf))), buf...)''','''		table = binary.AppendUvarint(append(table, zipSegRaw), uint64(to-cur))
		start := len(table)
		table = slices.Grow(table, int(to-cur))[:start+int(to-cur)]
		if err := repReadFullAt(src, table[start:], cur); err != nil {
			return err
		}''')
 elif item=='storebuild':
  replace('''		for _, j := range jobs[lo:hi] {
			buf := make([]byte, j.z.csize)
			if err := repReadFullAt(src, buf, j.data); err != nil {
				return nil, err
			}
			if j.stored {
				j.plain, j.ok = buf, true
				continue
			}
			wg.Add(1)''','''		var readErr error
		for _, j := range jobs[lo:hi] {
			if j.stored {
				j.ok = true
				continue
			}
			buf := make([]byte, j.z.csize)
			if readErr = repReadFullAt(src, buf, j.data); readErr != nil {
				break
			}
			wg.Add(1)''')
  replace('''		wg.Wait()
		if rerr != nil {
			return nil, rerr
		}
		for _, j := range jobs[lo:hi]''','''		wg.Wait()
		if readErr != nil {
			return nil, readErr
		}
		if rerr != nil {
			return nil, rerr
		}
		for _, j := range jobs[lo:hi]''')
  replace('''			if _, err := pw.Write(j.plain); err != nil {
				return nil, err
			}
			if j.stored {
				table = binary.AppendUvarint(append(table, zipSegStored), uint64(j.z.csize))
			} else {''','''			if j.stored {
				n, err := pw.ReadFrom(io.NewSectionReader(src, j.data, j.z.csize))
				if err != nil {
					return nil, err
				}
				if n != j.z.csize {
					return nil, io.ErrUnexpectedEOF
				}
				table = binary.AppendUvarint(append(table, zipSegStored), uint64(j.z.csize))
			} else {
				if _, err := pw.Write(j.plain); err != nil {
					return nil, err
				}''')
  replace('''			j.plain, j.units = nil, nil''','''			j.plain, j.skel, j.units = nil, nil, nil''')
 elif item=='stream':
  replace('''	case zipSegStored:
		buf := make([]byte, hi-lo)
		if k, _ := plain.ReadAt(buf, s.plain+lo); int64(k) != hi-lo {
			return fmt.Errorf("%w: zip plaintext short at %d", errRepShort, s.plain+lo)
		}
		_, err := w.Write(buf)
		return err''','''	case zipSegStored:
		buf := make([]byte, min(hi-lo, 1<<20))
		for lo < hi {
			p := buf[:min(int64(len(buf)), hi-lo)]
			if k, _ := plain.ReadAt(p, s.plain+lo); k != len(p) {
				return fmt.Errorf("%w: zip plaintext short at %d", errRepShort, s.plain+lo)
			}
			if k, err := w.Write(p); err != nil {
				return err
			} else if k != len(p) {
				return io.ErrShortWrite
			}
			lo += int64(len(p))
		}
		return nil''')
  replace('''		s := &segs[k]
		return zipWrite(s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w)''','''		s := &segs[k]
		lo, hi := max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out
		if s.kind == zipSegStored && hi-lo >= zipAheadBytes {
			return zipWrite(s, body, lo, hi, w)
		}
		return zipWrite(s, plain, lo, hi, w)''')
 elif item=='batch':
  replace('''		outs, errs := make([][]byte, hi-lo), make([]error, hi-lo)''','''		outs, errs := make([][]byte, hi-lo), make([]error, hi-lo)''') # one exact site
  needle = '\t\tif za, ok := plain.(*zipAhead); ok && batch > 0'
  pos=s.index(needle,s.index('func zipReadRange('))
  s=s[:pos]+'''		if hi-lo == 1 {
			if za, ok := plain.(*zipAhead); ok {
				za.limit = segs[lo].plain + segs[lo].plainLen
			}
			if err := clip(lo, w); err != nil {
				return err
			}
			lo = hi
			continue
		}
'''+s[pos:]
  replace('''	size int64
	lo   int64
	buf  []byte
}

const zipAheadBytes''','''	size  int64
	limit int64 // optional upper bound on speculative reads in this batch
	lo    int64
	buf   []byte
}

const zipAheadBytes''')
  replace('''		n := min(max(int64(len(p)), zipAheadBytes), z.size-off)''','''		end := z.size
		if z.limit > 0 {
			end = max(off+int64(len(p)), min(end, z.limit))
		}
		n := min(max(int64(len(p)), zipAheadBytes), end-off)''')
  needle = '\t\tif za, ok := plain.(*zipAhead); ok && batch > 0'
  pos=s.index(needle,s.index('func zipReadRange('))
  s=s[:pos]+'''		if za, ok := plain.(*zipAhead); ok {
			last := &segs[hi-1]
			za.limit = last.plain + last.plainLen
			if last.kind == zipSegStored {
				za.limit = last.plain + min(last.outLen, end-last.out)
			}
		}
'''+s[pos:]
 elif item=='ring':
  replace('''	win := repDFNewWindow(opt.MaxUnitPlain + 2*repIRwarmMax + 4096 + repIRdecodeAhead)
	var cc repIRcountCRC''','''	ringSize := opt.MaxUnitPlain + 2*repIRwarmMax + 4096 + repIRdecodeAhead
	if section, ok := plain.(*io.SectionReader); ok {
		// A section reader cannot supply bytes beyond its full size. Its entire
		// history fits if it is shorter than the usual rolling window.
		ringSize = int(min(int64(ringSize), section.Size()))
	}
	win := repDFNewWindow(ringSize)
	var cc repIRcountCRC''')
 elif item=='cache':
  replace('''	segs := make([]zipSeg, 0, n)
	var out, plain, cost int64''','''	segs := make([]zipSeg, 0, n)
	// RAW bytes, skeletons and units keep the single assembled table alive.
	// Charge its backing once, plus the segment and unit slice headers.
	backing := int64(cap(t))
	var out, plain, unitsCost int64
	var retainsTable bool''')
  replace('''			s.raw, s.outLen, t = t[:l], l, t[l:]''','''			s.raw, s.outLen, t = t[:l], l, t[l:]
			retainsTable = true''')
  replace('''			for range nu {
				l, ok := uv()''','''			if nu > 0 {
				s.units = make([][]byte, 0, nu)
			}
			retainsTable = true
			for range nu {
				l, ok := uv()''')
  replace('''		cost += int64(len(s.raw)+len(s.skel)) + 64
		segs = append(segs, s)''','''		unitsCost += int64(cap(s.units)) * 24
		segs = append(segs, s)''')
  replace('''		c.env.Cache.putDerived(c.ID, segs, cost+int64(cap(segs))*120)''','''		cost := 64 + int64(cap(segs))*120 + unitsCost
		if retainsTable {
			cost += backing
		}
		c.env.Cache.putDerived(c.ID, segs, cost)''')
 elif item!='stock':
  raise AssertionError(item)
Path(sys.argv[2]).write_text(s)
