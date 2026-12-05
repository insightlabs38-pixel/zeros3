from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m=sys.argv[3].split(',')
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)

if 'oracle' in m:
 r("""	prog, order := dwDcoreProgram(ops)
	_ = prog
	remap := map[int]int{}
	for i, b := range order {
		remap[b] = i
	}
	total := int64(dwDcoreEnvelopeFixed)""","""	remap, order := dwDcore_usedBases(ops)
	total := int64(dwDcoreEnvelopeFixed)""")

if 'varint' in m:
 r("""func dwDcore_uvLen(v uint64) int {
	var b [binary.MaxVarintLen64]byte
	return binary.PutUvarint(b[:], v)
}""","""func dwDcore_uvLen(v uint64) int {
	return max(1, (bits.Len64(v)+6)/7)
}""")

if 'stats' in m:
 r("""func dwDcoreStats(ops []dwDcoreOp) dwDcoreProgStats {
	remap, order := dwDcore_usedBases(ops)
	var s dwDcoreProgStats
	s.Bases = len(order)
	for _, o := range ops {""","""func dwDcoreStats(ops []dwDcoreOp) dwDcoreProgStats {
	remap := map[int]int{}
	var s dwDcoreProgStats
	for _, o := range ops {""")
 r("""		s.Copies++
		s.CopyBytes += o.N
		s.CopyProg += 1 + int64(dwDcore_uvLen(uint64(remap[o.Base]))+dwDcore_uvLen(uint64(o.Off))+dwDcore_uvLen(uint64(o.N)))""","""		id, ok := remap[o.Base]
		if !ok {
			id = s.Bases
			remap[o.Base] = id
			s.Bases++
		}
		s.Copies++
		s.CopyBytes += o.N
		s.CopyProg += 1 + int64(dwDcore_uvLen(uint64(id))+dwDcore_uvLen(uint64(o.Off))+dwDcore_uvLen(uint64(o.N)))""")

if 'bounds' in m:
 r("""	fixed := int64(dwDcoreEnvelopeFixed) + int64(s.Bases)*dwDcoreBaseRefBytes + 8
	e := dwDcoreEstimate{Stats: s, Upper: fixed + s.RawProgramBytes()}""","""	fixed := int64(dwDcoreEnvelopeFixed) + int64(s.Bases)*dwDcoreBaseRefBytes + 8
	// Each emitted operation can close at most one frame. The per-frame
	// header uses at most the varint widths of the full record totals.
	// Keep the old estimate clamp separate so comparator ordering is unchanged.
	raw := s.RawProgramBytes()
	maxFrames := int64(s.Copies) + int64(s.Lits)
	header := int64(1 + dwDcore_uvLen(uint64(s.CopyBytes+s.LitBytes)) + dwDcore_uvLen(uint64(raw)))
	baseBytes := fixed - 8
	upper := max(fixed+raw, baseBytes + raw + maxFrames*header + int64(dwDcore_uvLen(uint64(maxFrames))))
	e := dwDcoreEstimate{Stats: s, Upper: upper}""")
 r("""	if e.Est > e.Upper {
		e.Est = e.Upper
	}
	return e
}""","""	if clamp := fixed + raw; e.Est > clamp {
		e.Est = clamp
	}
	return e
}""")
 r("""	// Upper is a hard upper bound: the raw program inside an uncompressed
	// envelope. The exact size can never exceed it.""","""	// Upper includes raw program bytes and a conservative framing allowance.
	// It bounds the exact size for nonnegative, internally consistent ops.""")

if 'sample' in m:
 r("""	per := o.SampleBytes / o.Slices
	step := total / int64(o.Slices)
	out := make([]byte, 0, o.SampleBytes)""","""	per := o.SampleBytes / o.Slices
	step := total / int64(o.Slices)
	if per<=0 || step<=0 {
		return nil
	}
	out := make([]byte, 0, o.SampleBytes)""")
 r("""		smp := dwDcore_sampleLiterals(ops, s.LitBytes, o)
		if o.Entropy {""","""		var smp []byte
		// A sole literal that fits the sample can be borrowed here:
		// both size estimators consume it synchronously and do not retain it.
		if s.Lits==1 && s.LitBytes<=int64(o.SampleBytes) {
			for _,op:=range ops { if op.Base<0 && len(op.Lit)>0 { smp=op.Lit;break } }
		}
		if smp==nil { smp=dwDcore_sampleLiterals(ops,s.LitBytes,o) }
		if o.Entropy {""")

if 'tail' in m:
 r("""	if !wp.valid() || off < 0 || n < 0 || off > w.Size || n > w.Size-off {
		return nil, st, dwDcoreErrParams
	}
	v := dwDcore_newPageView(base, w.BaseSize, wp.PageSize, wp.CachePages)""","""	if !wp.valid() || off < 0 || n < 0 || off > w.Size || n > w.Size-off {
		return nil, st, dwDcoreErrParams
	}
	if n==0 { return []byte{},st,nil }
	v := dwDcore_newPageView(base, w.BaseSize, wp.PageSize, wp.CachePages)""")
 old="""	buf := make([]byte, w.maxWindow)
	for i := lo; i < len(w.frames) && int64(len(out)) < n; i++ {"""
 new="""	need:=w.maxWindow
	if lo<len(w.frames) && off+n<=w.tstart[lo]+w.frames[lo].tlen {
		need=w.frames[lo].tlen
	}
	buf := make([]byte, need)
	for i := lo; i < len(w.frames) && int64(len(out)) < n; i++ {"""

 a=s.index('func (w *dwDcoreWRecord) DecodeRange(')
 b=s.index('func (w *dwDcoreWRecord) DecodeRangeInto(',a)
 frag=s[a:b]
 assert frag.count(old)==1
 s=s[:a]+frag.replace(old,new)+s[b:]
 r("""	if n > 0 && int64(cap(*scratch)) < w.maxWindow {
		*scratch = make([]byte, w.maxWindow)
	}
	for i := lo;""","""	need:=w.maxWindow
	if lo<len(w.frames) && off+n<=w.tstart[lo]+w.frames[lo].tlen {
		need=w.frames[lo].tlen
	}
	if n > 0 && int64(cap(*scratch)) < need {
		*scratch = make([]byte, need)
	}
	for i := lo;""")

if 'oneworker' in m:
 r("""	const chunk = 1 << 20 // per-worker scan buffer: workers*(1 MiB+window) rather than workers*4 MiB
	var wg sync.WaitGroup""","""	const chunk = 1 << 20 // per-worker scan buffer: workers*(1 MiB+window) rather than workers*4 MiB
	if workers==1 {
		// Sequential scan and insertion have the same ordered slots as
		// the parallel plan. Hash each owned chunk once; exclude its halo.
		buf:=make([]byte,min(size,int64(chunk+p.Window-1)))
		var hh hash.Hash
		if known==nil { hh=sha256.New() } else { x.SHA=*known }
		for start:=int64(0);start<size;start+=chunk {
			end:=min(start+chunk+int64(p.Window)-1,size)
			b:=buf[:end-start]
			if _,err:=dwDcore_readFull(base,b,start);err!=nil {return nil,err}
			x.BuildReads+=int64(len(b))
			if hh!=nil { _,_=hh.Write(b[:min(chunk,len(b))]) }
			if len(b)<p.Window {continue}
			h:=dwDcore_rollInit(b[:p.Window])
			owned:=min(int64(chunk),size-int64(p.Window)+1-start)
			for i:=int64(0);i<owned;i++ {
				if x.sampled(h) && x.insertSeq(h,start+i) {x.Anchors++}
				if i+1<owned {h=dwDcore_rollNext(h,b[i],b[i+int64(p.Window)],p.Window)}
			}
		}
		if hh!=nil {hh.Sum(x.SHA[:0])}
		return x,nil
	}
	var wg sync.WaitGroup""")

if 'segment' in m:
 r("""	hdr := binary.AppendUvarint(nil, uint64(len(segs)))
	dir = append(hdr, dir...)
	out = append(binary.AppendUvarint(nil, uint64(len(dir))), dir...)
	units = []int64{int64(len(out))}
	for _, p := range segs {""","""	var hdr [binary.MaxVarintLen64]byte
	h := binary.AppendUvarint(hdr[:0],uint64(len(segs)))
	dlen:=len(h)+len(dir)
	n:=dwDcore_uvLen(uint64(dlen))+dlen
	for _,p:=range segs { n+=len(p) }
	out = binary.AppendUvarint(make([]byte,0,n),uint64(dlen))
	out = append(out,h...)
	out = append(out,dir...)
	units = make([]int64,1,len(segs)+1)
	units[0]=int64(len(out))
	for _, p := range segs {""")
if 'encodebuf' in m:
 a=s.index('func dwDcoreWEncode(')
 b=s.index('func ',a+8)
 full=s
 s=full[a:b]
 r("""	nwin := (tsize + wp.Window - 1) / wp.Window
	if nwin > dwDcoreWMaxFrames {""","""	nwin := tsize/wp.Window
	if tsize%wp.Window!=0{nwin++}
	if nwin > dwDcoreWMaxFrames {""")
 r("""	pool := sync.Pool{New: func() any { return make([]byte, wp.Window) }}
	var wg sync.WaitGroup""","""	pool := sync.Pool{New: func() any { return make([]byte, min(wp.Window,tsize)) }}
	var wg sync.WaitGroup""")

 s=full[:a]+s+full[b:]

if 'admission' in m:
 a=s.index('func dwDcoreWEncode(')
 b=s.index('func dwDcore_writeTable(',a)
 full=s
 s=full[a:b]
 i=s.index('\n\tnwin :=')
 j=s.index('\n\tinflight :=',i)
 s=s[:i]+s[j:]
 r("""	segmented := wp.Segment > 0 && wp.Segment < wp.Window
	coded := segmented && wp.Coded""","""	nwin := tsize/wp.Window
	if tsize%wp.Window!=0 { nwin++ }
	if nwin>dwDcoreWMaxFrames {
		return st,dwDcoreErrTooLarge
	}
	segmented := wp.Segment > 0 && wp.Segment < wp.Window
	if fmax:=min(tsize,wp.Window); segmented && fmax>0 && (fmax-1)/wp.Segment>=dwDcoreWMaxSegments {
		return st,dwDcoreErrTooLarge
	}
	coded := segmented && wp.Coded""")
 s=full[:a]+s+full[b:]

if 'pagering' in m:
 a=s.index('type dwDcore_pageView struct')
 b=s.index('func (v *dwDcore_pageView) forward',a)
 full=s
 s=full[a:b]
 r("""	order []int64
	cap   int""","""	order []int64
	next int
	cap   int""")
 r("""	if len(v.order) >= v.cap { // evict oldest, reuse its buffer
		old := v.order[0]
		v.order = v.order[1:]""","""	full := len(v.order)>=v.cap
	if full { // evict oldest, reuse its buffer and queue slot
		old := v.order[v.next]""")
 r("	v.order = append(v.order, n)","""	if full {
		v.order[v.next]=n
		v.next++
		if v.next==len(v.order) { v.next=0 }
	} else {
		v.order = append(v.order,n)
	}""")
 s=full[:a]+s+full[b:]

Path(sys.argv[2]).write_text(s)
