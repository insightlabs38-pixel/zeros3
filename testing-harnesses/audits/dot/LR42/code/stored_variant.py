from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
r('''	skel            []byte
	units           [][]byte
}

type zipEntry''','''	skel            []byte
	units           [][]byte
	storedDF        []zipStoredDEFLATE
}

type zipStoredDEFLATE struct {
	out, plain int64
	size uint16
	header byte
}

// The first block starts at bit zero. Every stored block ends on a byte
// boundary, so the next begins with exactly a five-byte header.
func zipStoredLayout(sk *repIRSkeleton, plain, output int64) []zipStoredDEFLATE {
	if sk.Codec != repIRPred || len(sk.Units) != 0 || len(sk.Blocks) == 0 || sk.TailPadLen != 0 || sk.TailPadBits != 0 {
		return nil
	}
	var out, pos int64
	var layout []zipStoredDEFLATE
	for _, b := range sk.Blocks {
		if b.Kind != repDFStored || b.StoredLen < 0 || b.StoredLen > 65535 || (!b.AutoPad && (b.PadLen != 5 || b.PadBits > 31)) {
			return nil
		}
		h := byte(0)
		if !b.AutoPad {
			h = b.PadBits << 3
		}
		if b.Final {
			h |= 1
		}
		layout = append(layout, zipStoredDEFLATE{out, pos, uint16(b.StoredLen), h})
		out += 5 + int64(b.StoredLen)
		pos += int64(b.StoredLen)
	}
	if out != output || pos != plain {
		return nil
	}
	return layout
}

type zipEntry''')
r('''				s.units, t = append(s.units, t[:l]), t[l:]
			}
		default:
			return nil, bad("segment type")''','''				s.units, t = append(s.units, t[:l]), t[l:]
			}
			if nu == 0 && pl >= 256<<10 {
				s.storedDF = zipStoredLayout(sk, pl, cl)
				cost += 24 * int64(cap(s.storedDF))
			}
		default:
			return nil, bad("segment type")''')
r('''	cw := &repClip{w: w, a: lo, b: hi}
	units := func''','''	if zipWantStoredDF(s, lo, hi) {
		return zipWriteStoredDF(s, plain, lo, hi, w)
	}
	cw := &repClip{w: w, a: lo, b: hi}
	units := func''')
r('''// zipAhead serves a ZIP's plaintext slices from a read-ahead window over the body (safe for concurrent entries).''','''func zipWantStoredDF(s *zipSeg, lo, hi int64) bool {
	return len(s.storedDF) > 0 && hi > lo && hi-lo <= 128<<10 && (lo > 0 || hi < s.outLen)
}

func zipWriteStoredDF(s *zipSeg, r io.ReaderAt, lo, hi int64, w io.Writer) error {
	i, _ := slices.BinarySearchFunc(s.storedDF, lo, func(b zipStoredDEFLATE, off int64) int {
		return cmp.Compare(b.out+5+int64(b.size), off+1)
	})
	var buf []byte
	write := func(p []byte) error {
		if n, err := w.Write(p); err != nil {
			return err
		} else if n != len(p) {
			return io.ErrShortWrite
		}
		return nil
	}
	for _, b := range s.storedDF[i:] {
		if b.out >= hi {
			break
		}
		data := b.out+5
		if a, z := max(lo, b.out)-b.out, min(hi, data)-b.out; a < z {
			var header [5]byte
			header[0] = b.header
			binary.LittleEndian.PutUint16(header[1:], b.size)
			binary.LittleEndian.PutUint16(header[3:], ^b.size)
			if err := write(header[a:z]); err != nil {
				return err
			}
		}
		at, end := max(lo, data), min(hi, data+int64(b.size))
		if at < end {
			n := int(end-at)
			buf = slices.Grow(buf[:0], n)[:n]
			if k, err := r.ReadAt(buf, s.plain+b.plain+at-data); k != n {
				return fmt.Errorf("%w: ZIP stored-DEFLATE section: %v", errRepShort, err)
			}
			if err := write(buf); err != nil {
				return err
			}
		}
	}
	return nil
}

// zipAhead serves a ZIP's plaintext slices from a read-ahead window over the body (safe for concurrent entries).''')
r('''		s := &segs[k]
		return zipWrite(s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w)
	}
	workers := min(runtime.GOMAXPROCS(0), 4)''','''		s := &segs[k]
		lo, hi := max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out
		if zipWantStoredDF(s, lo, hi) {
			return zipWrite(s, body, lo, hi, w)
		}
		return zipWrite(s, plain, lo, hi, w)
	}
	workers := min(runtime.GOMAXPROCS(0), 4)''')
Path(sys.argv[2]).write_text(s)
