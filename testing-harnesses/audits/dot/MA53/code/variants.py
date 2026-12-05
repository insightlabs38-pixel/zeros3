#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
    global s
    assert s.count(a)==1, (a,s.count(a))
    s=s.replace(a,b)
m=set(sys.argv[3:])
if 'scope' in m:
    # mark does not consult the global file census; observe/read-reachability
    # still get it. Keep both of the original authLoad phases and all CAS checks.
    rep('func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {\n\ta :=', '''func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {
	return s.newAuthReachCtxMode(res, true)
}

// A per-root mark does not observe the global index inventory. It still reads
// and validates all records and pieces of that root through the same paths.
func (s *Store) newAuthReachCtxMode(res *reachabilityResult, inventory bool) *authReachCtx {
	a :=''')
    a=s.index('func (s *Store) newAuthReachCtxMode')
    b=s.index('// load returns a record once',a)
    s=s[:a]+s[a:b].replace('if s.authMay() {','if inventory && s.authMay() {')+s[b:]
    rep('var res reachabilityResult\n\ta := s.newAuthReachCtx(&res)\n\tvar chunks []chunkRef',
        'var res reachabilityResult\n\ta := s.newAuthReachCtxMode(&res, false)\n\tvar chunks []chunkRef')
if 'sorted' in m:
    rep('''	have := map[[32]byte]bool{}
	files, ferr := s.authFiles()
	for _, f := range files {
		have[f] = true
	}
	idx := map[[32]byte]authVLoc{}''','''	// authFiles already returns digests in lexicographic order. Use the
	// immutable inventory directly, rather than duplicating it in a map.
	files, ferr := s.authFiles()
	idx := map[[32]byte]authVLoc{}''')
    rep('''		if err != nil || !have[sha] {
			return nil
		}
		var off int64''','''		if err != nil {
			return nil
		}
		if _, ok := slices.BinarySearchFunc(files, sha, func(a,b [32]byte) int { return bytes.Compare(a[:],b[:]) }); !ok {
			return nil
		}
		var off int64''')
if 'ordinal' in m:
    rep('vidx map[[32]byte]authVLoc','vidx *authVIndex')
    rep('func (s *Store) authVirtualIndex() map[[32]byte]authVLoc {','''func (s *Store) authVirtualIndex() *authVIndex {''')
    rep('idx := map[[32]byte]authVLoc{}','idx := &authVIndex{byChunk: make(map[[32]byte]authVSlot)}')
    rep('''		var off int64
		for _, c := range lm.man.Chunks {''','''		var off int64
		body := -1
		for _, c := range lm.man.Chunks {''')
    rep('''				if _, dup := idx[cs]; !dup {
					idx[cs] = authVLoc{sha, off, c.Length}
				}''','''				if _, dup := idx.byChunk[cs]; !dup {
					if body < 0 {
						body = len(idx.bodies)
						idx.bodies = append(idx.bodies, sha)
					}
					idx.byChunk[cs] = authVSlot{body, off, c.Length}
				}''')
    assert s.count('s.authVirtualIndex()[sum]')==3
    s=s.replace('s.authVirtualIndex()[sum]','s.authVirtualIndex().find(sum)')
    rep('''// authVirtualIndex maps''','''// authVIndex stores a body digest once per contributing manifest rather
// than once per CDC chunk. Logical first-claim order remains unchanged.
type authVIndex struct {
	bodies [][32]byte
	byChunk map[[32]byte]authVSlot
}
type authVSlot struct {
	body int
	off,ln int64
}
func (x *authVIndex) find(sum [32]byte) (authVLoc,bool) {
	p,ok:=x.byChunk[sum]
	if !ok { return authVLoc{},false }
	return authVLoc{x.bodies[p.body], p.off, p.ln},true
}

// authVirtualIndex maps''')
if 'cost' in m:
    rep('''	buf := make([]byte, min(n, body.Size()-off))
	if k, rerr := body.ReadAt(buf, off); k != len(buf) {''','''	width := min(n, body.Size()-off)
	// Pin availability and fetch accounting still use the verified piece
	// reader with the same full-range span schedule. Avoid copying bytes
	// to a disposable output buffer. Other body forms keep their path.
	if pin, ok := body.(*authPinBody); ok {
		if pin.q == nil { pin.q = newPieceSeq(pin.c, pin.rec.Pieces) }
		err := pin.q.coldCostAt(off, width)
		return ctx.fetched, true, err
	}
	buf := make([]byte, width)
	if k, rerr := body.ReadAt(buf, off); k != len(buf) {''')
    rep('''type authPinBody struct {''','''// coldCostAt is the pin-only measurement path. q is fresh and the caller
// already validated and clamped the range. It still reads and verifies each
// selected CAS piece exactly as one pieceSeq.ReadAt, including sparse spans.
func (q *pieceSeq) coldCostAt(off,n int64) error {
	for n>0 && off < q.size {
		i := sort.Search(len(q.offs),func(i int) bool { return q.offs[i]>off })-1
		p:=q.pieces[i]
		lo:=off-q.offs[i]
		hi:=min(p.Len,lo+n)
		if i!=q.lastI || lo<q.lastAt || hi>q.lastAt+int64(len(q.last)) {
			var data []byte
			var at int64
			var err error
			if q.c.sparse && q.c.ranged && hi-lo<p.Len {
				data,at,err=q.c.readPieceSpan(p,lo,hi-lo)
			} else {
				data,err=q.c.readPiece(p)
			}
			if err!=nil{return err}
			q.lastI,q.last,q.lastAt=i,data,at
		}
		take:=min(n,int64(len(q.last[lo-q.lastAt:])))
		if take==0 { return io.ErrUnexpectedEOF }
		off+=take
		n-=take
	}
	if n!=0{return io.EOF}
	return nil
}

type authPinBody struct {''')
if 'dir' in m:
    a=s.index('func openAuthSimilarityRun(')
    b=s.index('// lookup bounds reads',a)
    z=s[a:b]
    lo=z.index('	directory := make([]byte')
    hi=z.index('	var raw [authSimilarityMaxEntry]byte',lo)
    z=z[:lo]+'''	r := &authSimilarityRun{authSimilarityLayout: layout, src: src, size: size,
		generation: gen, count: uint32(count), directory: make([]uint32, (int(layout.base)-layout.header)/4)}
	crc, sha := crc32.New(castagnoliTable), sha256.New()
	verified := io.MultiWriter(crc, sha)
	verified.Write(header[:layout.header])

	// Directory and postings share one verified stream and the same 64 KiB
	// read buffer; retain only the decoded directory.
	stream := io.NewSectionReader(src, int64(layout.header), size-int64(layout.header)-4)
	reader := bufio.NewReaderSize(io.TeeReader(stream, verified), 64<<10)
	var prev uint32
	for i:=0;i<len(r.directory); {
		n:=min(len(r.directory)-i, (64<<10)/4)
		data,err:=reader.Peek(n*4)
		if err!=nil{return nil,err}
		for j:=0;j<n;j++ {
			off := binary.LittleEndian.Uint32(data[j*4:])
			if off<prev || off>r.count || i==0&&off!=0 {
				return nil,fmt.Errorf("%w: bucket directory at %d",errAuthSimilarityRun,i)
			}
			r.directory[i],prev=off,off
			i++
		}
		if _,err:=reader.Discard(n*4);err!=nil{return nil,err}
	}
	if prev != r.count {
		return nil, fmt.Errorf("%w: bucket directory end", errAuthSimilarityRun)
	}
''' + z[hi:]
    s=s[:a]+z+s[b:]
if 'read' in m:
    a=s.index('func openAuthSimilarityRun(')
    b=s.index('// lookup bounds reads',a)
    z=s[a:b]
    lo=z.index('	var raw [authSimilarityMaxEntry]byte')
    hi=z.index('	var trailer [4]byte',lo)
    z=z[:lo]+'''	// Validate bounded contiguous postings in place in the existing reader
	// rather than copying each entry to a private array. Still inspect all
	// entries before accepting the CRC/SHA and published run.
	for bucket := 0; bucket+1 < len(r.directory); bucket++ {
		start, end := r.directory[bucket], r.directory[bucket+1]
		var lastFeature uint64
		var lastID uint32
		for i := start; i < end; {
			count := min(end-i, uint32((32<<10)/r.entry))
			width := int(count)*r.entry
			data, err := reader.Peek(width)
			for j:=0;j+r.entry<=len(data);j+=r.entry {
				feature,id,valid:=r.posting(data[j:j+r.entry])
				if !valid || id==0 || i>start&&(feature<lastFeature||feature==lastFeature&&id<=lastID) {
					return nil, fmt.Errorf("%w: posting order, feature or ID at %d", errAuthSimilarityRun, i)
				}
				lastFeature,lastID=feature,id
				r.highestID=max(r.highestID,id)
				i++
			}
			if err != nil {
				if err==io.EOF && len(data)%r.entry!=0 {err=io.ErrUnexpectedEOF}
				return nil,err
			}
			if _,err:=reader.Discard(width);err!=nil{return nil,err}
		}
	}
''' + z[hi:]
    s=s[:a]+z+s[b:]
if 'write' in m:
    a=s.index('func writeAuthSimilarityRun(')
    b=s.index('\ntype authSimilarityStageReport',a)
    z=s[a:b]
    old='''	var raw [authSimilarityMaxEntry]byte
	for i, e := range entries {
		if e.id == 0 || i != 0 && entries[i-1] == e {
			return fmt.Errorf("%w: duplicate or zero catalog ID", errAuthSimilarityRun)
		}
		binary.LittleEndian.PutUint64(raw[:8], e.feature&layout.mask)
		binary.LittleEndian.PutUint32(raw[layout.entry-4:], e.id)
		if _, err := body.Write(raw[:layout.entry]); err != nil {
			return err
		}
	}'''
    new='''	// Fill only the capacity the buffered writer already owns. A complete
	// batch is accounted into the same CRC and output stream once.
	var raw [authSimilarityMaxEntry]byte
	buf := out.AvailableBuffer()
	for i, e := range entries {
		if e.id == 0 || i != 0 && entries[i-1] == e {
			return fmt.Errorf("%w: duplicate or zero catalog ID", errAuthSimilarityRun)
		}
		if cap(buf)-len(buf) < layout.entry {
			if _, err := body.Write(buf); err != nil { return err }
			if err:=out.Flush(); err!=nil { return err }
			buf=out.AvailableBuffer()
		}
		binary.LittleEndian.PutUint64(raw[:8], e.feature&layout.mask)
		binary.LittleEndian.PutUint32(raw[layout.entry-4:], e.id)
		buf = append(buf, raw[:layout.entry]...)
	}
	if len(buf)>0 {
		if _, err:=body.Write(buf); err!=nil { return err }
	}'''
    assert z.count(old)==1
    s=s[:a]+z.replace(old,new)+s[b:]
Path(sys.argv[2]).write_text(s)
