func (s *repIXRefSpool) Append(pos int64, stream, class uint8, b []byte) error {
	// Charge the original logical record size so packing cannot raise the
	// admitted work or change the order, count, or payload-size budget.
	if s.reading || pos < 0 || pos < s.last || len(b) > 16<<20 || s.size > s.limit || int64(len(b))+14 > s.limit-s.size {
		return repIXbad("reference spool limits/order")
	}
	delta := uint64(pos) - uint64(max(s.last, 0))
	h := binary.AppendUvarint(s.header[:0], delta)
	switch {
	case stream < 8 && class == 0 && len(b) < 16:
		h = append(h, stream<<4|byte(len(b)))
	case stream < 8 && class < 16 && len(b) < 256 && (stream != 7 || class != 15):
		h = append(h, 0x80|stream<<4|class, byte(len(b)))
	default:
		h = binary.AppendUvarint(append(h, 0xff, stream, class), uint64(len(b)))
	}
	if len(h)+len(b) <= len(s.joined) {
		n := copy(s.joined[:], h)
		n += copy(s.joined[n:], b)
		if count, err := s.writer.Write(s.joined[:n]); err != nil {
			return err
		} else if count != n {
			return io.ErrShortWrite
		}
	} else {
		for _, p := range [][]byte{h, b} {
			if n, err := s.writer.Write(p); err != nil {
				return err
			} else if n != len(p) {
				return io.ErrShortWrite
			}
		}
	}
	s.size += int64(len(b)) + 14
	s.last = pos
	s.count++
	return nil
}

// Port source: zeros3-z3/idxref/spool.go
func (s *repIXRefSpool) Rewind() error {
	if e := s.writer.Flush(); e != nil {
		return e
	}
	s.reading = true
	s.readCount = 0
	s.readLast = 0
	_, e := s.f.Seek(0, io.SeekStart)
	s.reader.Reset(s.f)
	return e
}

func (s *repIXRefSpool) refBody(n int) []byte {
	if cap(s.buf) < n {
		s.buf = make([]byte, n)
	} else {
		s.buf = s.buf[:n]
	}
	return s.buf
}

func (s *repIXRefSpool) finishRef(delta int64, stream, class byte, b []byte) repIXSpoolRef {
	s.readLast += delta
	s.readCount++
	return repIXSpoolRef{s.readLast, stream, class, b}
}

// Port source: zeros3-z3/idxref/spool.go
func (s *repIXRefSpool) Next() (repIXSpoolRef, error) {
	if !s.reading {
		return repIXSpoolRef{}, repIXbad("reference spool not rewound")
	}
	// Never refill in the speculative peek. The long/header-boundary path
	// owns every actual read and treats an incomplete record as incomplete.
	if q := min(258, s.reader.Buffered()); q >= 2 {
		p, err := s.reader.Peek(q)
		if err == nil && p[0] < 128 {
			nSkip, n := 0, 0
			var stream, class byte
			if p[1] < 128 {
				stream, nSkip, n = p[1]>>4, 2, int(p[1]&15)
			} else if p[1] != 0xff && q >= 3 {
				stream, class = (p[1]>>4)&7, p[1]&15
				nSkip, n = 3, int(p[2])
			}
			if nSkip != 0 && nSkip+n <= q {
				delta := int64(p[0])
				if delta > math.MaxInt64-s.readLast {
					return repIXSpoolRef{}, repIXbad("reference position")
				}
				b := s.refBody(n)
				copy(b, p[nSkip:nSkip+n])
				if _, err := s.reader.Discard(nSkip + n); err != nil {
					return repIXSpoolRef{}, err
				}
				return s.finishRef(delta, stream, class, b), nil
			}
		}
	}
	return s.nextRefFull()
}

func repIXRefUnexpected(err error) error {
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

func (s *repIXRefSpool) nextRefFull() (repIXSpoolRef, error) {
	delta, err := binary.ReadUvarint(s.reader)
	if err != nil {
		if s.readCount < s.count {
			err = repIXRefUnexpected(err)
		}
		return repIXSpoolRef{}, err
	}
	if delta > uint64(math.MaxInt64-s.readLast) {
		return repIXSpoolRef{}, repIXbad("reference position")
	}
	h, err := s.reader.ReadByte()
	if err != nil {
		return repIXSpoolRef{}, repIXRefUnexpected(err)
	}
	var stream, class byte
	var n uint64
	switch {
	case h < 128:
		stream, n = h>>4, uint64(h&15)
	case h != 0xff:
		stream, class = (h>>4)&7, h&15
		length, err := s.reader.ReadByte()
		if err != nil {
			return repIXSpoolRef{}, repIXRefUnexpected(err)
		}
		n = uint64(length)
	default:
		if stream, err = s.reader.ReadByte(); err != nil {
			return repIXSpoolRef{}, repIXRefUnexpected(err)
		}
		if class, err = s.reader.ReadByte(); err != nil {
			return repIXSpoolRef{}, repIXRefUnexpected(err)
		}
		if n, err = binary.ReadUvarint(s.reader); err != nil {
			return repIXSpoolRef{}, repIXRefUnexpected(err)
		}
	}
	if n > 16<<20 {
		return repIXSpoolRef{}, repIXbad("reference record limit")
	}
	b := s.refBody(int(n))
	if _, err = io.ReadFull(s.reader, b); err != nil {
		return repIXSpoolRef{}, repIXRefUnexpected(err)
	}
	return s.finishRef(int64(delta), stream, class, b), nil
}
