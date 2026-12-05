import pathlib,sys
def change(s, a, b):
    if s.count(a) != 1:
        raise ValueError((s.count(a), a))
    return s.replace(a,b)
def seq(s):
    s=change(s,'func repZSdecodeSeqs(s *repZSseqHdr)', 'func repZSdecodeSeqs(s *repZSseqHdr, scratch []repZSseqRec)')
    s=change(s,'trip = make([]repZSseqRec, s.n)', '''if cap(scratch) >= s.n {
		trip = scratch[:s.n]
	} else {
		trip = make([]repZSseqRec, s.n, max(s.n, 2*cap(scratch)))
	}''')
    s=change(s,'lbuf      []byte\n\thist      repZShistory','lbuf      []byte\n\ttrip      []repZSseqRec // reused after synchronous unit encoding\n\thist      repZShistory')
    s=change(s,'''if trip, rank, err = repZSdecodeSeqs(&h.seq); err != nil {
			return repZSBlockRec{}, nil, nil, err
		}''','''if trip, rank, err = repZSdecodeSeqs(&h.seq, p.trip); err != nil {
			return repZSBlockRec{}, nil, nil, err
		}
		p.trip = trip''')
    return s
def writer(s):
    s=change(s,'func repZSencodeSeqs(tabs [3]*repZSfseTable, trip []repZSseqRec, rank [3]uint32)', 'func repZSencodeSeqs(dst []byte, tabs [3]*repZSfseTable, trip []repZSseqRec, rank [3]uint32)')
    s=change(s,'''var w repZSrevWriter
	extras := func''','''w := repZSrevWriter{buf: dst}
	extras := func''')
    s=change(s,'''stream, err := repZSencodeSeqs(tabs, trip, k.Rank)
	if err != nil {
		return nil, err
	}
	out = append(out, k.Modes)
	out = append(out, k.TabBytes...)
	return append(out, stream...), nil''','''out = append(out, k.Modes)
	out = append(out, k.TabBytes...)
	return repZSencodeSeqs(out, tabs, trip, k.Rank)''')
    return s
def inverse(s, variant):
    # Predefined tables are published as read-only; dynamic tables are locally owned.
    s=change(s,'''t.initEnc()
		repZSpredTables[i] = t''','''t.initEnc()
		t.initInv()
		repZSpredTables[i] = t''')
    if variant=='eager':
        return s
    s=change(s,'''// Dense inverse of prev, built once the table has served enough lookups to repay
	// it: inv[sym*len(dec)+next] is the state prev would find, plus one (0: none).
	inv   []uint16''','''// Compact dense inverse of multi-state symbols, constructed on first hot use.
	// invRow maps the symbol to a row; zeros in a row denote absent transitions.
	invRow []uint8
	inv   []uint16''')
    s=change(s,'''size := len(t.dec)
	t.inv = make([]uint16, len(t.counts)*size)
	for s := range t.counts {
		seg := t.byBase[t.symOff[s]:t.symOff[s+1]]
		row := t.inv[s*size : (s+1)*size]''','''size := len(t.dec)
	rows := 0
	t.invRow = make([]uint8, len(t.counts))
	for s := range t.counts {
		if t.symOff[s+1]-t.symOff[s] > 1 {
			t.invRow[s] = uint8(rows)
			rows++
		}
	}
	t.inv = make([]uint16, rows*size)
	for s := range t.counts {
		seg := t.byBase[t.symOff[s]:t.symOff[s+1]]
		if len(seg) < 2 {
			continue
		}
		base := int(t.invRow[s])*size
		row := t.inv[base : base+size]''')
    s=change(s,'''if t.inv == nil && t.calls < 128 {
		t.calls++
		if t.calls == 128 {
			t.initInv()
		}
	}
	if t.inv != nil && uint(next) < uint(len(t.dec)) {
		u := t.inv[sym*len(t.dec)+next]''','''seg := t.byBase[t.symOff[sym]:t.symOff[sym+1]]
	if len(seg) == 0 {
		return 0, 0, 0, false
	}
	if len(seg) == 1 {
		u := seg[0]
		d := t.dec[u]
		delta := next-int(d.base)
		if uint(delta) >= 1<<d.nb {
			return 0, 0, 0, false
		}
		return int(u), uint32(delta), int(d.nb), true
	}
	if t.inv == nil && t.calls < 128 {
		t.calls++
		if t.calls == 128 {
			t.initInv()
		}
	}
	if t.inv != nil && uint(next) < uint(len(t.dec)) {
		u := t.inv[int(t.invRow[sym])*len(t.dec)+next]''')
    s=change(s,'''seg := t.byBase[t.symOff[sym]:t.symOff[sym+1]]
	// first index''','''// first index''')
    return s
def known(s):
    # Use precisely the compressed-block proof encoder's decoded sequence tables.
    # Keep independent replay and every decode/re-emit comparison unchanged.
    s=change(s,'repZSbuildCompressed(&pre, &rec, out, trip)', 'repZSbuildCompressedUsing(&pre, &rec, out, trip, &h.seq.tabs)')
    a='func repZSbuildCompressed(st *repZScodingState, k *repZSBlockRec, plain []byte, trip []repZSseqRec) ([]byte, error) {'
    s=change(s,a,a+'''
	return repZSbuildCompressedUsing(st, k, plain, trip, nil)
}

func repZSbuildCompressedUsing(st *repZScodingState, k *repZSBlockRec, plain []byte, trip []repZSseqRec, parsed *[3]*repZSfseTable) ([]byte, error) {''')
    s=change(s,'''tabs, used, err := repZSparseSeqTables(k.Modes, k.TabBytes, st.fse)
	if err != nil || used != len(k.TabBytes) {
		return nil, repZSErrMismatch
	}''','''var tabs [3]*repZSfseTable
	if parsed != nil {
		// Input scan already checked these exact modes and description bytes.
		tabs = *parsed
	} else {
		t, used, err := repZSparseSeqTables(k.Modes, k.TabBytes, st.fse)
		if err != nil || used != len(k.TabBytes) {
			return nil, repZSErrMismatch
		}
		tabs = t
	}''')
    return s
def main():
    s=pathlib.Path(sys.argv[1]).read_text()
    mode=sys.argv[2]
    if mode in ('eager','compact','combined'):
        s=inverse(s,'eager' if mode=='eager' else 'compact')
    if mode in ('seq','combined'):
        s=seq(s)
    if mode in ('writer','combined'):
        s=writer(s)
    if mode in ('known','combined'):
        s=known(s)
    pathlib.Path(sys.argv[3]).write_text(s)
if __name__ == '__main__':
    main()
