from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func openLocRun(');b=s.index('// spanN is span',a)
x=s[a:b]
i=x.index('\traw := make([]byte, int(count)*2+nbk*4)')
j=x.index('\t// The table holds',i)
x=x[:i]+'''	large := r.count >= 65536
	var raw []byte
	r.fps = make([]uint16, r.count)
	r.tbl = make([]uint32, nbk+1)
	wantCRC := binary.LittleEndian.Uint32(hdr[28:])
	if large {
		if err := readLocRunTables(br, r.fps, r.tbl, wantCRC); err != nil {
			return fail(err)
		}
	} else {
		raw = make([]byte, int(count)*2+nbk*4)
		if _, err := io.ReadFull(br, raw); err != nil {
			return fail(err)
		}
		if crc32.Checksum(raw, castagnoliTable) != wantCRC {
			return fail(errors.New("fingerprint section checksum mismatch"))
		}
		for i := range r.fps {
			r.fps[i] = binary.LittleEndian.Uint16(raw[i*2:])
		}
		for i := 1; i <= nbk; i++ {
			r.tbl[i] = binary.LittleEndian.Uint32(raw[r.count*2+(i-1)*4:])
		}
	}
'''+x[j:]
x=x.replace('\tr.tbl = make([]uint32, nbk+1)\n\tfor b := 1;', '\tfor b := 1;',1)
x=x.replace('\t\tr.tbl[b] = binary.LittleEndian.Uint32(raw[r.count*2+(b-1)*4:])\n','',1)
x=x.replace('\trows := 0\n','\tif large && np != 0 {\n\t\tr.packs = make([]locRunPack, 0, int(np))\n\t}\n\trows := 0\n',1)
prefix='''// readLocRunTables decodes the fingerprint section without retaining its
// second, raw copy. The successive Peek views die before Discard/Peek.
func readLocRunTables(br *bufio.Reader, fps []uint16, table []uint32, wantCRC uint32) error {
	chunk := min(64<<10, br.Size())
	var sum uint32
	read := 0
	peek := func(n int) ([]byte, error) {
		p, err := br.Peek(n)
		if err == io.EOF && (read != 0 || len(p) != 0) {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, err
		}
		read += n
		sum = crc32.Update(sum, castagnoliTable, p)
		return p, nil
	}
	for i := 0; i < len(fps); {
		n := min(chunk/2, len(fps)-i)
		p, err := peek(2 * n)
		if err != nil {
			return err
		}
		for j := range n {
			fps[i+j] = binary.LittleEndian.Uint16(p[2*j:])
		}
		if _, err = br.Discard(2*n); err != nil {
			return err
		}
		i += n
	}
	for i := 1; i < len(table); {
		n := min(chunk/4, len(table)-i)
		p, err := peek(4 * n)
		if err != nil {
			return err
		}
		for j := range n {
			table[i+j] = binary.LittleEndian.Uint32(p[4*j:])
		}
		if _, err = br.Discard(4*n); err != nil {
			return err
		}
		i += n
	}
	if sum != wantCRC {
		return errors.New("fingerprint section checksum mismatch")
	}
	return nil
}

'''
Path(sys.argv[2]).write_text(s[:a]+prefix+x+s[b:])
