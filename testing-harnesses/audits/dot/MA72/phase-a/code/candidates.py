from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m=sys.argv[3].split(',')
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)

if 'table' in m:
 r("""	var table []byte
	for i, m := range r.Members {
		switch {
		case i < int(nc):""","""	var table []byte
	if nt > 1 {
		// A capacity hint only. The original ordered verification below
		// remains responsible for every member and every error.
		total := int64(0)
		valid := true
		for _, m := range r.Members[nc : nc+nt] {
			if m.Role != repStored || m.Size < 0 || m.Size > splMaxTable-total {
				valid = false
				break
			}
			total += m.Size
		}
		if valid { table = make([]byte, 0, total) }
	}
	for i, m := range r.Members {
		switch {
		case i < int(nc):""")
 r("""			table = append(table, b...)
		default:
			if m.Role != repBody {""","""			if nt == 1 {
				// getExact returns an owned, authenticated immutable slice.
				table = b
			} else {
				table = append(table, b...)
			}
		default:
			if m.Role != repBody {""")

if 'segments' in m:
 r("""	t := &splTable{children: children, raw: int64(len(b))}
	var out, plain int64""","""	// Every segment consumes at least a kind and one length byte.
	// Hint allocation without trusting count relative to the available data.
	capacity := min(n, int64(len(p))/2, max(0, rep.Size))
	t := &splTable{children: children, raw: int64(len(b)), segs: make([]splSeg, 0, capacity)}
	var out, plain int64""")

if 'hard' in m:
 r("""	repOut   int64
}

func splAppendSeg""","""	repOut   int64
	hard     bool
}

func splAppendSeg""")
 r("""			t.pageOut += s.outLen
		default:""","""			t.pageOut += s.outLen
			t.hard = t.hard || s.rec[0] == repPQCodecLZ4Raw || s.rec[0] == repPQCodecBrotli
		default:""")
 r("""	for _, sg := range t.segs {
		if sg.kind == splPage && (sg.rec[0] == repPQCodecLZ4Raw || sg.rec[0] == repPQCodecBrotli) {
			return true
		}
	}
	return false
}

// walkSplice""","""	return t.hard
}

// walkSplice""")

if 'scratch' in m:
 r("""func splWrite(c *repCall, s *splSeg, d io.ReaderAt, a, b int64, w io.Writer) error {
	switch s.kind {
	case splCopy:
		buf := make([]byte, min(b-a, 1<<20))""","""func splWrite(c *repCall, s *splSeg, d io.ReaderAt, a, b int64, w io.Writer, scratch *[]byte) error {
	switch s.kind {
	case splCopy:
		buf := slices.Grow((*scratch)[:0], int(min(b-a, 1<<20)))[:min(b-a, 1<<20)]
		*scratch = buf""")
 r("""	window := splBodyWindow{src: d, size: t.plain}
	for i := range t.segs {""","""	window := splBodyWindow{src: d, size: t.plain}
	var scratch []byte
	for i := range t.segs {""")
 r("""	if err := splWrite(c, s, body, s.out, s.out+s.outLen, c.W); err != nil""","""	if err := splWrite(c, s, body, s.out, s.out+s.outLen, c.W, &scratch); err != nil""")
 r("""	window := splBodyWindow{src: d, size: t.plain}
	for ; i < len(t.segs)""","""	window := splBodyWindow{src: d, size: t.plain}
	var scratch []byte
	for ; i < len(t.segs)""")
 r("""	if err := splWrite(c, s, body, max(off, s.out), min(end, s.out+s.outLen), w); err != nil""","""	if err := splWrite(c, s, body, max(off, s.out), min(end, s.out+s.outLen), w, &scratch); err != nil""")

if 'clip' in m:
 r("""	multiple := i+1 < len(t.segs) && t.segs[i+1].out < end
	window := splBodyWindow{src: d, size: t.plain}""","""	multiple := i+1 < len(t.segs) && t.segs[i+1].out < end
	limit := t.plain
	if multiple {
		last := sort.Search(len(t.segs), func(k int) bool { return t.segs[k].out >= end }) - 1
		for ; last >= i; last-- {
			s := &t.segs[last]
			if s.kind == splCopy {
				limit = s.plain + min(end-s.out, s.outLen)
				break
			}
			if s.kind == splPage {
				limit = s.plain + s.plainLen
				break
			}
		}
	}
	window := splBodyWindow{src: d, size: limit}""")

if 'build' in m:
 r("""	var members []repMember
	copyRaw := func(a, n int64) error {
		if n == 0 {
			return nil
		}
		if _, err := io.Copy(dw, io.NewSectionReader(ra, a, n)); err != nil {""","""	var members []repMember
	var transfer []byte
	copySpan := func(r io.ReaderAt, a, n int64) error {
		if transfer == nil { transfer = make([]byte, 32<<10) }
		_, err := io.CopyBuffer(dw, io.NewSectionReader(r, a, n), transfer)
		return err
	}
	copyRaw := func(a, n int64) error {
		if n == 0 {
			return nil
		}
		if err := copySpan(ra, a, n); err != nil {""")
 r("""			if _, err := io.Copy(dw, io.NewSectionReader(u.plainF, 0, u.plainLen)); err != nil {""","""			if err := copySpan(u.plainF, 0, u.plainLen); err != nil {""")

if 'crop' in m:
 a=s.index('func splPageReplay(')
 d=s.index('\tout, err := repPQNewCompressor(codec, repStructuredParquetLimits()).Replay(r, plain)',a)
 b=s.index('func splMarshalPageRec(',d)
 part=s[a:d].replace('func splPageReplay(rec, plain []byte, outLen int64) ([]byte, error) {',
                     'func splParsePageRec(rec []byte) (int, repPQCompRec, error) {')
 part=part.replace('return nil, fmt.Errorf', 'return 0, repPQCompRec{}, fmt.Errorf')
 s=s[:a]+part+"""	return codec, r, nil
}

func splPageReplay(rec, plain []byte, outLen int64) ([]byte, error) {
	codec, r, err := splParsePageRec(rec)
	if err != nil { return nil,err }
"""+s[d:b]+"""
type splPageClip struct { lo, hi, limit, at int64; picked []byte }

func (w *splPageClip) Write(p []byte) (int,error) {
	n := int64(len(p))
	if n>w.limit-w.at { return 0, fmt.Errorf("%w: page grows beyond its verified length",errSplice) }
	lo,hi:=max(w.lo,w.at),min(w.hi,w.at+n)
	if lo<hi { w.picked=append(w.picked,p[lo-w.at:hi-w.at]...) }
	w.at+=n
	return len(p),nil
}

func splPageReplaySlice(rec, plain []byte, size,lo,hi int64)([]byte,error) {
	kind,r,err:=splParsePageRec(rec)
	if err!=nil { return nil,err }
	if lo<0 || hi<lo || hi>size { return nil,errSplice }
	c:=repPQNewCompressor(kind,repStructuredParquetLimits())
	w:=splPageClip{lo:lo,hi:hi,limit:size,picked:make([]byte,0,hi-lo)}
	switch r.ID {
	case repPQCompZstd:
		err=c.replayZstd(&w,r,plain)
	case repPQCompSnapCmds:
		var commands []repSNCmd
		commands,err=repSNUnmarshal(r.Cmds,int64(len(plain)),repSNLimits{MaxDecoded:c.lim.MaxPage})
		if err==nil { err=repSNReplay(&w,plain,commands) }
	default:
		return nil,errSplice
	}
	if err!=nil { return nil,fmt.Errorf("%w: page replay: %v",errSplice,err) }
	if w.at!=size || int64(len(w.picked))!=hi-lo {
		return nil,fmt.Errorf("%w: page replays to %d of %d bytes",errSplice,w.at,size)
	}
	return w.picked,nil
}

"""+s[b:]
 r("""		} else {
			out, err = replay()
		}
		if err != nil {""","""		} else if b-a < s.outLen && len(s.rec)>=2 && (s.rec[1]==repPQCompZstd || s.rec[1]==repPQCompSnapCmds) {
			plain, err := splReadD(d,s.plain,s.plainLen)
			if err!=nil { return err }
			selected,err:=splPageReplaySlice(s.rec,plain,s.outLen,a-s.out,b-s.out)
			if err!=nil { return err }
			_,err=w.Write(selected)
			return err
		} else {
			out, err = replay()
		}
		if err != nil {""")

if 'guard' in m:
 r("""	if off < 0 || n < 0 || off+n > c.Rep.Size {
		return fmt.Errorf("%w: range", errRepLimit)
	}
	d, err := splBody(c)""","""	if off < 0 || n < 0 || off > c.Rep.Size || n > c.Rep.Size-off {
		return fmt.Errorf("%w: range", errRepLimit)
	}
	d, err := splBody(c)""")
if 'short' in m:
 a=s.index('// splWrite produces object bytes')
 b=s.index('// splBodyWindow reuses reads',a)
 frag=s[a:b]
 frag=frag.replace('if _, err := w.Write(buf[:n]); err != nil {','if err := splWriteExactly(w,buf[:n]); err != nil {')
 frag=frag.replace("""_, err = w.Write(out[a-s.out : b-s.out])
		return err""","return splWriteExactly(w,out[a-s.out : b-s.out])")
 frag=frag.replace("""_, err = w.Write(buf.Bytes()[a-s.out : b-s.out])
		return err""","return splWriteExactly(w,buf.Bytes()[a-s.out : b-s.out])")
 frag=frag.replace("""_,err=w.Write(selected)
			return err""","return splWriteExactly(w,selected)")
 s=s[:a]+"""func splWriteExactly(w io.Writer,p []byte) error {
	n,err:=w.Write(p)
	if err==nil && n!=len(p){ return io.ErrShortWrite }
	return err
}

"""+frag+s[b:]

Path(sys.argv[2]).write_text(s)
