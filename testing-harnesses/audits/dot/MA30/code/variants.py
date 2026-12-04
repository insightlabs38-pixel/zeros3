from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();flags=set(sys.argv[3].split(','))
def rep(a,b,n=1):
 global s
 assert s.count(a)==n,(s.count(a),n,a[:140])
 s=s.replace(a,b)
def part(start,end,a,b,n=1):
 global s
 i=s.index(start);j=s.index(end,i+len(start))
 q=s[i:j];assert q.count(a)==n,(q.count(a),n,a[:100])
 s=s[:i]+q.replace(a,b)+s[j:]
if 'rangebuf' in flags:
 part('func concatLargeRange','// repOpenReader','''	buf := make([]byte, 64<<10)
	for at := lo;''','''	if hi <= lo {return nil}
	buf := make([]byte, min(64<<10, hi-lo))
	for at := lo;''')
if 'onehint' in flags:
 part('func (src *storeRepSource) ReadAt','// ---- SQLite kind','''		if _, cached := src.pre[ref.SHA]; !cached && !(src.lastD != nil && src.last == ref.SHA) {
			// Fetch ahead along the descriptor: one coalesced read for several chunks.
			var sums [][32]byte
			var lens []int64
			for k := i; k < len(d.Refs) && k < i+packRunMaxRecords && offs[k] < off+int64(n)+span; k++ {''','''		if _, cached := src.pre[ref.SHA]; !cached && !(src.lastD != nil && src.last == ref.SHA) &&
			i+1 < len(d.Refs) && offs[i+1] < off+int64(n)+span {
			// A single hint is already a no-op in prefetchSums.
			var sums [][32]byte
			var lens []int64
			for k := i; k < len(d.Refs) && k < i+packRunMaxRecords && offs[k] < off+int64(n)+span; k++ {''')
if 'hitlen' in flags:
 rep('''// chunk returns one verified production chunk. length < 0 means unknown.''','''// repChunkLength also applies to verified cached data: a verified content
// identity and the current descriptor's declared length are separate checks.
func repChunkLength(sum [32]byte, data []byte, length int64) ([]byte,error) {
	if length>=0&&int64(len(data))!=length {
		return nil,fmt.Errorf("%w: chunk %x is %d bytes, expected %d",errRepMismatch,sum[:6],len(data),length)
	}
	return data,nil
}

// chunk returns one verified production chunk. length < 0 means unknown.''')
 part('func (src *storeRepSource) chunk','// Prefetch fetches the leading','''		return src.lastD, nil''','''		return repChunkLength(sum,src.lastD,length)''')
 part('func (src *storeRepSource) chunk','// Prefetch fetches the leading','''	if d, ok := src.pre[sum]; ok {
		return d, nil
	}''','''	if d, ok := src.pre[sum]; ok {
		return repChunkLength(sum,d,length)
	}''')
if 'cache-account' in flags:
 part('func (src *storeRepSource) prefetchEnts','func (src *storeRepSource) ReadAt','''				src.pre[rs[k]] = cp
				src.preB += len(cp)''','''				src.preB += len(cp) - len(src.pre[rs[k]])
				src.pre[rs[k]] = cp''')
if 'skip-warm' in flags:
 part('func (src *storeRepSource) prefetchEnts','func (src *storeRepSource) ReadAt','''	for i := 0; i < len(ents) && src.preB < repPrefetchCap; {''','''	// Keep the same relative order for misses. All retained values here
	// were verified against their complete digest before insertion.
	out:=ents[:0]
	for _,e:=range ents {
		if _,ok:=src.pre[e.sum];!ok && !(src.lastD!=nil&&src.last==e.sum){out=append(out,e)}
	}
	ents=out
	for i := 0; i < len(ents) && src.preB < repPrefetchCap; {''')
if 'readers' in flags:
 part('func (src *storeRepSource) readerFor','// repChunkLength' if 'hitlen' in flags else '// chunk returns','''		src.prOrd = src.prOrd[1:]''','''		copy(src.prOrd,src.prOrd[1:])
		src.prOrd=src.prOrd[:len(src.prOrd)-1]''')
if 'borrow-last' in flags:
 part('type storeRepSource struct','// repCodecTrace counts','''	lastD []byte
''','''	lastD []byte
	lastOwner *packRunReader // lastD may alias only this request-local reader's arena
''')
 part('func (src *storeRepSource) release','func (src *storeRepSource) desc','''	src.pre, src.preB, src.lastD = nil, 0, nil''','''	src.pre, src.preB, src.lastD, src.lastOwner = nil, 0, nil, nil''')
 part('func (src *storeRepSource) readerFor','// repChunkLength' if 'hitlen' in flags else '// chunk returns','''	if r, ok := src.prs[pack]; ok {
		return r
	}''','''	if r, ok := src.prs[pack]; ok {
		// Both callers are about to overwrite this reader's buffer or
		// arena. Invalidate the borrowed view before either can happen.
		if r==src.lastOwner{src.lastD,src.lastOwner=nil,nil}
		return r
	}''')
 part('func (src *storeRepSource) readerFor','// repChunkLength' if 'hitlen' in flags else '// chunk returns','''		src.prs[old].close()''','''		r:=src.prs[old]
		if r==src.lastOwner{src.lastD,src.lastOwner=nil,nil}
		r.close()''')
 part('func (src *storeRepSource) chunk','// Prefetch fetches the leading','''	var data []byte''','''	var data []byte
	var owner *packRunReader''')
 part('func (src *storeRepSource) chunk','// Prefetch fetches the leading','''			out, errs := src.readerFor(loc.pack).read([][32]byte{sum}, []packLoc{loc})
			if errs[0] == nil {
				data = append([]byte(nil), out[0]...)
''','''			r:=src.readerFor(loc.pack)
			out, errs := r.read([][32]byte{sum}, []packLoc{loc})
			if errs[0] == nil {
				data,owner=out[0],r
''')
 part('func (src *storeRepSource) chunk','// Prefetch fetches the leading','''	if data == nil {
		var err error''','''	if data == nil {
		owner=nil
		var err error''')
 part('func (src *storeRepSource) chunk','// Prefetch fetches the leading','''	src.last, src.lastD = sum, data''','''	src.last,src.lastD,src.lastOwner=sum,data,owner''')
if 'borrow-virtual' in flags:
 assert 'borrow-last' in flags
 rep('''func (src *storeRepSource) chunk(sum [32]byte, length int64) ([]byte, error) {
	if src.lastD != nil && src.last == sum {''','''func (src *storeRepSource) chunk(sum [32]byte, length int64) ([]byte,error) {
	return src.chunkView(sum,length,false)
}

// chunkView returns a borrowed packed span only to virtual ReadAt, which
// holds the source mutex and copies before the next source operation.
func (src *storeRepSource) chunkView(sum [32]byte, length int64, borrow bool) ([]byte, error) {
	if src.lastD != nil && src.last == sum {
		if !borrow && src.lastOwner!=nil {
			src.lastD=bytes.Clone(src.lastD)
			src.lastOwner=nil
		}''')
 part('func (src *storeRepSource) chunkView','// Prefetch fetches the leading','''				data,owner=out[0],r
''','''				if borrow {data,owner=out[0],r} else {data=bytes.Clone(out[0])}
''')
 part('func (src *storeRepSource) ReadAt','// ---- SQLite kind','src.chunk(ref.SHA, int64(ref.Len))','src.chunkView(ref.SHA,int64(ref.Len),true)')
if 'sql-page' in flags:
 rep('''// page rebuilds page idx from its entry; dst is reused when large enough.
func (rc *sqliteRecipe) page(c *repCall, e sqliteEntry, idx int64) ([]byte, error) {''','''// page rebuilds page idx using request-local scratch only for split pages.
func (rc *sqliteRecipe) page(c *repCall, e sqliteEntry, idx int64, scratch *[]byte) ([]byte, error) {''')
 part('func (rc *sqliteRecipe) page','func entryIDs','''	out := make([]byte, 0, rc.pageSize)
	out = binary.BigEndian.AppendUint32(out, uint32(head))
	return append(out, body...), nil''','''	if cap(*scratch)<rc.pageSize{*scratch=make([]byte,0,rc.pageSize)}
	out:=binary.BigEndian.AppendUint32((*scratch)[:0],uint32(head))
	*scratch=append(out,body...)
	return *scratch,nil''')
 part('func (repSQLiteDecoder) Decode','func (repSQLiteDecoder) Expand','''	for k := int64(0);''','''	var pageBuf []byte
	for k := int64(0);''')
 part('func (repSQLiteDecoder) Decode','func (repSQLiteDecoder) Expand','rc.page(c, e, k*int64(rc.fanout)+int64(j))','rc.page(c, e, k*int64(rc.fanout)+int64(j), &pageBuf)')
 part('func sqliteReadRange','// encodeSQLite','''	for pos := off;''','''	var pageBuf []byte
	for pos := off;''')
 part('func sqliteReadRange','// encodeSQLite','rc.page(c, ents[pg-k*int64(rc.fanout)], pg)','rc.page(c, ents[pg-k*int64(rc.fanout)], pg, &pageBuf)')
if 'sql-node' in flags:
 rep('''func parseSQLiteNode(nb []byte, want int64) ([]sqliteEntry, error) {
	out := make([]sqliteEntry, 0, want)
	pos := 0''','''func parseSQLiteNode(nb []byte, want int64) ([]sqliteEntry, error) {
	return parseSQLiteNodeInto(nb,want,nil)
}

func parseSQLiteNodeInto(nb []byte, want int64, scratch []sqliteEntry) ([]sqliteEntry, error) {
	out:=scratch[:0]
	if int64(cap(out))<want {out=make([]sqliteEntry,0,want)}
	pos := 0''')
 rep('''func (rc *sqliteRecipe) loadNode(c *repCall, k int64) ([]sqliteEntry, error) {''','''func (rc *sqliteRecipe) loadNode(c *repCall,k int64, scratch []sqliteEntry) ([]sqliteEntry,error) {''')
 part('func (rc *sqliteRecipe) loadNode','// page rebuilds','parseSQLiteNode(nb, rc.pagesIn(k))','parseSQLiteNodeInto(nb, rc.pagesIn(k),scratch)')
 for begin,end,it in [('func (repSQLiteDecoder) Decode','func (repSQLiteDecoder) Expand','for k := int64(0);'),('func (repSQLiteDecoder) Expand','// sqliteReadRange','for k := int64(0);'),('func sqliteReadRange','// encodeSQLite','for pos := off;')]:
  part(begin,end,'\t'+it,'\tvar entryBuf []sqliteEntry\n\t'+it)
  part(begin,end,'ents, err := rc.loadNode(c, k)','ents, err := rc.loadNode(c, k, entryBuf)')
  part(begin,end,'''		if err != nil {
			return err
		}
''','''		if err != nil {
			return err
		}
		entryBuf=ents
''')
if 'sql-small' in flags:
 rep('head = append([]byte(sqliteRecipeTag), binary.AppendUvarint(nil, uint64(ps))...)','head = binary.AppendUvarint([]byte(sqliteRecipeTag),uint64(ps))')
 part('func sqliteEncode','// sqliteRecipe','''		tb := make([]byte, tail)
		if err := repReadFullAt(r, tb, npages*int64(ps)); err != nil {
			return nil, nil, err
		}
		head = append(head, tb...)''','''		old := len(head)
		head=slices.Grow(head,int(tail))[:old+int(tail)]
		if err:=repReadFullAt(r,head[old:],npages*int64(ps));err!=nil{return nil,nil,err}''')
 rep('''func entryIDs(ents []sqliteEntry) [][32]byte {
	ids''','''func entryIDs(ents []sqliteEntry) [][32]byte {
	if len(ents)<2 {return nil} // callers only use these as multi-entry hints
	ids''')
if 'car-geometry' in flags:
 part('func (rep *carRep) sectionLen','// buildCAR',"return int64(len(binary.AppendUvarint(nil, uint64(cl+r.length)))) + cl + r.length","return int64((bits.Len64(uint64(cl+r.length)|1)+6)/7) + cl + r.length")
 part('func (rep *carRep) writeSection','func (repCARDecoder) Decode','''
	cid := rep.cidOf(r)
	buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
	buf = append(buf, cid...)''','''
	buf = binary.AppendUvarint(buf[:0], uint64(rep.cidLen(r))+uint64(len(d)))
	if r.derived {
		buf = append(buf,rep.prefixes[r.prefix]...)
		buf=append(buf,r.sum[:]...)
	} else {
		buf=append(buf,r.cid...)
	}''')
if 'car-header' in flags:
 part('type carRep struct','func (rep *carRep) cidOf','''	indexBytes []byte
''','''	indexBytes []byte
	hdrOnce sync.Once
	hdrMemo [carV2HeaderLen]byte
''')
 part('func (rep *carRep) v2Header','func (rep *carRep) indexBytesOrRebuilt','''	return carDeriveHeader(rep.char[:], len(rep.padBefore), rep.payloadSize(), len(rep.padAfter), rep.indexMode != carIndexNone)''','''	rep.hdrOnce.Do(func(){
		rep.hdrMemo=carDeriveHeader(rep.char[:],len(rep.padBefore),rep.payloadSize(),len(rep.padAfter),rep.indexMode!=carIndexNone)
	})
	return rep.hdrMemo''')
if 'car-sparse' in flags:
 rep('''
	idxMemo []byte
}

func (rep *carRep) cidOf''','''
	idxMemo []byte
	rangeOnce sync.Once
	rangeBase []int64
}

const carRangeStride=128

func (rep *carRep) rangeStart(off int64)(int,int64) {
	rep.rangeOnce.Do(func(){
		rep.rangeBase=make([]int64,0,(len(rep.refs)+carRangeStride-1)/carRangeStride)
		var at int64
		for i:=range rep.refs{
			if i%carRangeStride==0 {rep.rangeBase=append(rep.rangeBase,at)}
			at+=rep.sectionLen(&rep.refs[i])
		}
	})
	k:=sort.Search(len(rep.rangeBase),func(k int)bool{return rep.rangeBase[k]>off})-1
	if k<0{return 0,0}
	return k*carRangeStride,rep.rangeBase[k]
}

func (rep *carRep) cidOf''')
 part('func carReadRange','// encodeCAR','''
	var buf []byte
	for i := range rep.refs {''','''
	var buf []byte
	start := 0
	if c.env.Cache!=nil && len(rep.refs)>=2048 && off-pos>=1<<20 {
		var skip int64
		start,skip=rep.rangeStart(off-pos)
		pos+=skip
	}
	for i := start;i<len(rep.refs);i++ {''')
if 'car-eager' in flags:
 assert 'car-sparse' in flags and 'car-geometry' in flags
 part('type carRep struct','func (rep *carRep) cidOf','rangeOnce sync.Once','payloadMemo int64')
 part('func (rep *carRep) rangeStart','func (rep *carRep) cidOf','''	rep.rangeOnce.Do(func(){
		rep.rangeBase=make([]int64,0,(len(rep.refs)+carRangeStride-1)/carRangeStride)
		var at int64
		for i:=range rep.refs{
			if i%carRangeStride==0 {rep.rangeBase=append(rep.rangeBase,at)}
			at+=rep.sectionLen(&rep.refs[i])
		}
	})
''','')
 part('func (rep *carRep) payloadSize','func (rep *carRep) v2Header','''	n := int64(len(binary.AppendUvarint(nil, uint64(len(rep.header))))) + int64(len(rep.header))''','''	if rep.payloadMemo>0{return rep.payloadMemo}
	n := int64(len(binary.AppendUvarint(nil, uint64(len(rep.header))))) + int64(len(rep.header))''')
 part('func unmarshalCAR','type repCARDecoder','''	for i := uint64(0); i < n; i++ {
		var r carRef''','''	wide:=n>=2048
	needGeometry:=wide || (rep.v2&&rep.hdrExact==nil)
	var at int64
	if wide {rep.rangeBase=make([]int64,0,min((n+carRangeStride-1)/carRangeStride,256))}
	for i := uint64(0); i < n; i++ {
		var r carRef''')
 part('func unmarshalCAR','type repCARDecoder','''		rep.refs = append(rep.refs, r)
	}
	if p != len(b) {''','''		if needGeometry {
			if wide&&i%carRangeStride==0 {rep.rangeBase=append(rep.rangeBase,at)}
			at+=rep.sectionLen(&r)
		}
		rep.refs = append(rep.refs, r)
	}
	if needGeometry{
		h:=uint64(len(rep.header))
		rep.payloadMemo=at+int64(h)+int64((bits.Len64(h|1)+6)/7)
	}
	if p != len(b) {''')
if 'car-late-index' in flags:
 part('func carReadRange','// encodeCAR','var pre, idx []byte','var pre []byte')
 part('func carReadRange','// encodeCAR','\n\t\tidx = rep.indexBytesOrRebuilt()','')
 part('func carReadRange','// encodeCAR','''		if err := emit(idx); err != nil {
			return err
		}''','''		if pos < end && rep.v2 {
			if err:=emit(rep.indexBytesOrRebuilt());err!=nil{return err}
		}''')
if 'car-slice' in flags:
 part('func carReadRange','// encodeCAR','		cid := rep.cidOf(r)\n','')
 part('func carReadRange','// encodeCAR','''		buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
		buf = append(append(buf, cid...), d...)
		if err := emit(buf); err != nil {
			return err
		}''','''		cidLen:=rep.cidLen(r)
		encodedLen:=uint64(cidLen)+uint64(len(d))
		h:=cidLen+int64((bits.Len64(encodedLen|1)+6)/7)
		e := pos+h+int64(len(d))
		lo,hi := max(off,pos)-pos,min(end,e)-pos
		var selected []byte
		if lo>=h {
			selected=d[lo-h:hi-h]
		} else {
			buf = binary.AppendUvarint(buf[:0], uint64(cidLen)+uint64(len(d)))
			if r.derived {
				buf=append(buf,rep.prefixes[r.prefix]...)
				buf=append(buf,r.sum[:]...)
			} else {
				buf=append(buf,r.cid...)
			}
			if hi<=h{selected=buf[lo:hi]}else{buf=append(buf,d[:hi-h]...);selected=buf[lo:]}
		}
		if _,err:=w.Write(selected);err!=nil{return err}
		pos=e''')
Path(sys.argv[2]).write_text(s)
