from pathlib import Path
s=Path("tmp/control/zeros3.go").read_text()
def put(v,u):
    p=Path("tmp",v,"zeros3.go");p.parent.mkdir(parents=True,exist_ok=True);p.write_text(u)
def scope(s,a,b,fn):
    i=s.index(a); j=s.index(b,i+len(a))
    return s[:i]+fn(s[i:j])+s[j:]
def catalog(s):
    def fn(f):
        f=f.replace('members: map[repPQID]int{}, seen: map[repPQID]bool{}','index:map[repPQID]uint64{}',1)
        f=f.replace('members map[repPQID]int','index map[repPQID]uint64',1)
        f=f.replace('\n\tseen    map[repPQID]bool','',1)
        a=f.index('\tif !e.seen[id]')
        b=f.index('\n\treturn e.user',a)
        f=f[:a]+"""    state:=e.index[id]
    if state&1==0 {
        e.index[id]=state|1
        e.st.ClassBytes[class]+=int64(len(data))
        e.st.ClassCount[class]++
    }"""+f[b:]
        a=f.index('\tif i, ok := e.members[id];')
        j=f.index('\n}',a)
        f=f[:a]+"""    state:=e.index[id]
    if x:=state>>1;x!=0 {return int(x)-1}
    i:=len(e.digests)
    e.index[id]=uint64(i+1)<<1|state&1
    e.digests=append(e.digests,id)
    return i"""+f[j:]
        assert 'e.seen' not in f and 'e.members' not in f
        return f
    return scope(s,'func repPQEncode(', 'func (e *repPQencoder) read(',fn)
def sizing(s):
    def fn(f):
        a='e.rec = &repPQRecipe{Size: size, Cols: make([]repPQColRec, len(f.Columns))}'
        b='''e.rec = &repPQRecipe{Size: size, Cols: make([]repPQColRec, len(f.Columns)),
        Segs:make([]repPQSeg,0,min(len(spans),4096))}'''
        assert a in f
        f=f.replace(a,b,1)
        a='for _, n := range sw.w.nodes {'
        assert a in f
        return f.replace(a,'*sw.to=slices.Grow(*sw.to,len(sw.w.nodes))\n '+a,1)
    return scope(s,'func repPQEncode(', 'type repPQencoder struct',fn)
def stream(s):
    def prep(f):
        return f.replace('value func(rec []byte) error','value func(rec []byte) error\n values func(*repPQrecs)error',1)
    def feed(f):
        a='if sk.value != nil {'
        assert a in f
        return f.replace(a,'if sk.values!=nil {return sk.values(&pc.vals)}\n    '+a,1)
    def chunk(f):
        a='value: func(rec []byte) error { return e.vs[ci].add(rec, 1) },'
        assert a in f
        return f.replace(a,'values: e.vs[ci].addValues,',1)
    s=scope(s,'type repPQsink struct', 'type repPQAnalyzer struct',prep)
    s=scope(s,'func repPQfeed(', 'func (a *repPQAnalyzer) Content(',feed)
    s=scope(s,'func (e *repPQencoder) chunk(', 'func (e *repPQencoder) opaque(',chunk)
    i=s.index('func (s *repPQstreamWriter) add(rec')
    return s[:i]+"""// addValues preserves a call to the same cutter at every record
// boundary. Positional modes can copy their known contiguous groups.
func (s *repPQstreamWriter) addValues(r *repPQrecs) error {
    if s.cut.mode==repPQCutPage {
        s.buf=append(s.buf,r.buf...)
        s.items+=uint64(r.n)
        s.Records+=int64(r.n)
        return nil
    }
    if s.cut.mode==repPQCutFixed {
        for i:=0;i<r.n; {
            count:=min(r.n-i,s.cut.fixed-s.cut.n)
            a,b:=0,0
            if r.fixed!=0 {a,b=i*r.fixed,(i+count)*r.fixed} else {
                if i!=0 {a=r.ends[i-1]}
                b=r.ends[i+count-1]
            }
            s.buf=append(s.buf,r.buf[a:b]...)
            s.items+=uint64(count)
            s.Records+=int64(count)
            s.cut.n+=count
            i+=count
            if s.cut.n==s.cut.fixed {
                s.cut.n=0
                if err:=s.closeGroup();err!=nil{return err}
            }
        }
        return nil
    }
    for i:=0;i<r.n;i++ {
        if err:=s.add(r.at(i),1);err!=nil{return err}
    }
    return nil
}

"""+s[i:]
def footerSnapshot(s):
    def open(f):
        return f.replace('lim       repPQLimits','tail [8]byte\n lim       repPQLimits',1).replace('Raw: raw, lim: lim','Raw: raw, tail:tail, lim: lim',1)
    def span(f):
        a='b, err := e.read(s.Off, s.Len)'
        assert a in f
        f=f.replace(a,'''var b []byte
    var err error
    if s.Kind==repPQSpanFooter && s.Off==e.f.FooterOff && s.Len==int64(len(e.f.Raw)+8) &&
       s.Len<=e.opt.Limits.norm().MaxPage {
        b=make([]byte,0,s.Len)
        b=append(b,e.f.Raw...)
        b=append(b,e.f.tail[:]...)
    }else {
        b,err=e.read(s.Off,s.Len)
    }''',1)
        return f
    s=scope(s,'type repPQFile struct','type repPQschemaElem struct',open)
    return scope(s,'func (e *repPQencoder) span(','func (e *repPQencoder) streams(',span)
put('catalog',catalog(s));put('sizing',sizing(s));put('stream',stream(s));put('footer',footerSnapshot(s))
x=stream(sizing(catalog(s)))
put('selected',x);put('selected-footer',footerSnapshot(x))

def bulkContent(s):
    def fn(f):
        a=f.index('\n    for i:=0;i<r.n;i++ {')
        before=f[:a]
        rest=f[a:]
        return before+"""
    if s.cut.mode==repPQCutContent {
        start,begin:=0,0
        for i:=0;i<r.n;i++ {
            // r.at is a read-only record. Decide original cut boundaries
            // before copying the contiguous span that reaches each cut.
            if !s.cut.feed(r.at(i)){continue}
            end:=0
            if r.fixed>0 {end=(i+1)*r.fixed} else {end=r.ends[i]}
            s.buf=append(s.buf,r.buf[start:end]...)
            added:=i+1-begin
            s.items+=uint64(added)
            s.Records+=int64(added)
            if err:=s.closeGroup();err!=nil{return err}
            start,begin=end,i+1
        }
        if begin<r.n {
            s.buf=append(s.buf,r.buf[start:]...)
            s.items+=uint64(r.n-begin)
            s.Records+=int64(r.n-begin)
        }
        return nil
    }
"""+rest
    return scope(s,'func (s *repPQstreamWriter) addValues(', 'func (s *repPQstreamWriter) add(rec',fn)
put('bulk',bulkContent(x))

def transferValue(s):
    old='values func(*repPQrecs)error'
    assert old in s
    return s.replace(old,'values func(repPQrecs)error',1).replace('sk.values(&pc.vals)','sk.values(pc.vals)',1).replace('addValues(r *repPQrecs)','addValues(r repPQrecs)',1)
put('value',transferValue(x))
put('bulk-value',transferValue(bulkContent(x)))
def directValues(s):
    return (s.replace('values func(*repPQrecs)error','valueWriter *repPQstreamWriter',1)
        .replace('if sk.values!=nil {return sk.values(&pc.vals)}','if sk.valueWriter!=nil {return sk.valueWriter.addValues(&pc.vals)}',1)
        .replace('values: e.vs[ci].addValues,','valueWriter:e.vs[ci],',1))
put('direct',directValues(x))
put('bulk-direct',directValues(bulkContent(x)))

def reciprocal(s):
    def cutter(f):
        f=f.replace('min, max, p uint64','min, max, p uint64\n recip uint64',1)
        a='return repPQcutter{mode: o.Cut, min: t / 4, max: 4 * t, p: max(t*3/4, 1), fixed: max(o.FixedCount, 1)}'
        assert a in f
        f=f.replace(a,'''p:=max(t*3/4,1)
    return repPQcutter{mode:o.Cut,min:t/4,max:4*t,p:p,recip:(uint64(1)<<32)/p,fixed:max(o.FixedCount,1)}''',1)
        a='if pos >= c.min && uint64(uint32(c.h>>32))%c.p == 0 {'
        assert a in f
        f=f.replace(a,'if !pending && pos >= c.min && repPQcutDivisible(uint32(c.h>>32),c.p,c.recip) {',1)
        return f
    i=s.index('type repPQcutter struct')
    s=s[:i]+"""// With R=floor(2^32/d), n<2^32 implies (n*R)>>32 is
// floor(n/d) or one less. A divisible n has remainder 0 or d.
func repPQcutDivisible(n uint32,d,r uint64) bool {
    q:=(uint64(n)*r)>>32
    remainder:=uint64(n)-q*d
    return remainder==0 || remainder==d
}

"""+s[i:]
    return scope(s,'type repPQcutter struct','const (\n\trepPQnodeMin',cutter)
put('reciprocal',reciprocal(s))
put('full',reciprocal(directValues(bulkContent(x))))
