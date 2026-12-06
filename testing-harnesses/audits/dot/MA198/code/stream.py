from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('\tnbk := 1 << nb\n',s.index('func openLocRun('));b=s.index('\tif uint64(rows)',a)
new=r'''	nbk := 1 << nb
	off := locRunHeader + int64(count)*locRunRow
	br := bufio.NewReaderSize(io.NewSectionReader(f, off, size-off), int(min(size-off, 64<<10)))
	if err := r.readBounds(br, nbk, binary.LittleEndian.Uint32(hdr[28:])); err != nil {
		return fail(err)
	}
	rows, err := r.readPacks(br, int(np), binary.LittleEndian.Uint32(hdr[32:]))
	if err != nil {
		return fail(err)
	}
'''
s=s[:a]+new+s[b:]
a=s.index('// span is the rows')
s=s[:a]+r'''// readBounds decodes the persistent fingerprint/bucket section using the
// reader's buffer as its only serialized scratch. Check every boundary
// before slicing and preserve checksum failure precedence.
func (r *locRun) readBounds(br *bufio.Reader, nbk int, want uint32) error {
	r.fps = make([]uint16, r.count)
	r.tbl = make([]uint32, nbk+1)
	var crc uint32
	for start := 0; start < r.count; {
		n := min(r.count-start, br.Size()/2)
		p, err := br.Peek(n*2)
		if err != nil {
			return err
		}
		crc = crc32.Update(crc, castagnoliTable, p)
		for i := range r.fps[start:start+n] {
			r.fps[start+i] = binary.LittleEndian.Uint16(p[i*2:])
		}
		br.Discard(n*2)
		start += n
	}
	for start := 1; start <= nbk; {
		n := min(nbk-start+1, br.Size()/4)
		p, err := br.Peek(n*4)
		if err != nil {
			return err
		}
		crc = crc32.Update(crc, castagnoliTable, p)
		for i := range r.tbl[start:start+n] {
			r.tbl[start+i] = binary.LittleEndian.Uint32(p[i*4:])
		}
		br.Discard(n*4)
		start += n
	}
	if crc != want {
		return errors.New("fingerprint section checksum mismatch")
	}
	for i, lo := range r.tbl[:nbk] {
		hi := r.tbl[i+1]
		if hi < lo || hi > uint32(r.count) || !slices.IsSorted(r.fps[lo:hi]) {
			return errors.New("bucket table has invalid bounds or order")
		}
	}
	if r.tbl[nbk] != uint32(r.count) {
		return errors.New("bucket table does not cover the rows")
	}
	return nil
}

func (r *locRun) readPacks(br *bufio.Reader, count int, want uint32) (int, error) {
	r.packs = make([]locRunPack, 0, count)
	var crc uint32
	var decodeErr error
	rows := 0
	for start := 0; start < count; {
		n := min(count-start, br.Size()/locRunPackEntry)
		raw, err := br.Peek(n*locRunPackEntry)
		if err != nil {
			return 0, err
		}
		crc = crc32.Update(crc, castagnoliTable, raw)
		if decodeErr == nil {
			for i := range n {
				p, err := getLocRunPack(raw[i*locRunPackEntry:])
				if err != nil {
					decodeErr = err
					break
				}
				rows += p.rows
				r.packs = append(r.packs, p)
			}
		}
		br.Discard(n*locRunPackEntry)
		start += n
	}
	if crc != want {
		return 0, errors.New("pack table checksum mismatch")
	}
	return rows, decodeErr
}

'''+s[a:]
p.write_text(s)
