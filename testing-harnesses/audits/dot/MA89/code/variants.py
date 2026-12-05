from pathlib import Path
s=Path("tmp/control/zeros3.go").read_text()
def put(v,u):
    p=Path("tmp",v,"zeros3.go");p.parent.mkdir(parents=True,exist_ok=True);p.write_text(u)
def scope(s,a,b,fn):
    i=s.index(a);j=s.index(b,i+len(a));return s[:i]+fn(s[i:j])+s[j:]
def exactIO(s):
    def dec(f):
        f=f.replace('d := repPQnewDecoder(rec, get, lim)','if n == 0 { return repPQRangeStats{},nil }\n d := repPQnewDecoder(rec, get, lim)',1)
        f=f.replace('_, err := w.Write(p.b[p.a:p.z])','err := repPQwriteExact(w,p.b[p.a:p.z])',1)
        f=f.replace('if _, err := w.Write(b[a:z]); err != nil {','if err := repPQwriteExact(w,b[a:z]); err != nil {',1)
        f=f.replace('''			if err != nil {
				drain(0)
				return d.stats, err
			}''','''            if err != nil {
                // A serial read would have returned the older page/sink
                // error before preparing this job.
                if older:=drain(0);older!=nil { return d.stats,older }
                return d.stats,err
            }''',1)
        return f
    n=s.index('func repPQdecodeRange(')
    s=s[:n]+"""// A misbehaving Writer may report a short write without an error; account
// for that consistently in both sequential and ordered parallel replay.
func repPQwriteExact(w io.Writer,p []byte) error {
    if len(p)==0 {return nil}
    n,err:=w.Write(p)
    if err==nil && n!=len(p) {err=io.ErrShortWrite}
    return err
}

"""+s[n:]
    s=scope(s,'func repPQdecodeRange(', 'func repPQreplayWorkers(',dec)
    def seek(f):
        a='''v, _ := repPQreadUv(rec)
    lr.level, lr.remain = uint8(v&15), items-skip
    return nil'''.replace('    ','\t')
        assert a in f
        return f.replace(a,'''return lr.activate(rec,items,skip)
}

func (lr *repPQlevelReader) activate(rec []byte,items,skip uint64)error {
    v,k:=repPQreadUv(rec)
    if k<=0 || skip>items {return repPQrecipeErr("invalid definition run")}
    if int(v&15)>lr.maxDef {return repPQrecipeErr("definition level %d above %d",v&15,lr.maxDef)}
    lr.level,lr.remain=uint8(v&15),items-skip
    return nil''',1)
    return scope(s,'func (lr *repPQlevelReader) seek(', 'func (lr *repPQlevelReader) read(',seek)
def layout(s):
    def levels(f):
        a=f.index('([]uint8, error)')
        i=f.index('\n}',a)
        f=f[:a]+"""([]uint8, int, error) {
    out:=make([]uint8,n)
    present:=0
    for at:=0;at<n; {
        if lr.remain==0 {
            rec,items,err:=lr.cur.next()
            if errors.Is(err,io.EOF){return nil,0,repPQrecipeErr("the level stream ends before the page does")}
            if err!=nil{return nil,0,err}
            if err:=lr.activate(rec,items,0);err!=nil{return nil,0,err}
            continue
        }
        take:=int(min(lr.remain,uint64(n-at)))
        area:=out[at:at+take]
        if lr.level!=0 {
            if take<24 {
                for i:=range area {area[i]=lr.level}
            }else {
                area[0]=lr.level
                for p:=1;p<take;p*=2 {copy(area[p:],area[:p])}
            }
        }
        if int(lr.level)==lr.maxDef {present+=take}
        at+=take
        lr.remain-=uint64(take)
    }
    return out,present,nil"""+f[i:]
        return f
    def prep(f):
        f=f.replace('if pc.defs, err = cs.l.read(n); err != nil {','if pc.defs, pc.present, err = cs.l.read(n); err != nil {',1)
        a=f.index('\t\t\tpc.present = 0')
        b=f.index('\t\t\tif pc.present != s.Present',a)
        return f[:a]+f[b:]
    s=scope(s,'func (lr *repPQlevelReader) read(', 'type repPQcolState struct',levels)
    return scope(s,'func (d *repPQdecoder) pagePrep(', 'type repPQpageJob struct',prep)
def dict(s):
    def fn(f):
        f=f.replace('var vals repPQrecs','var vals repPQrecs\n var predicted map[string]uint32',1)
        f=f.replace('seen := make(map[string]struct{}, min(n, 1<<16))','predicted = make(map[string]uint32, min(n, 1<<16))',1)
        f=f.replace('if _, ok := seen[string(rec)]; !ok {\n\t\t\t\tseen[string(rec)] = struct{}{}','if _, ok := predicted[string(rec)]; !ok {\n\t\t\t\tpredicted[string(rec)] = uint32(vals.n)',1)
        f=f.replace('dd := repPQnewDict(vals)','''var dd *repPQdict
    if predicted!=nil {dd=&repPQdict{vals:vals,idx:predicted}} else {dd=repPQnewDict(vals)}''',1)
        return f
    return scope(s,'func (d *repPQdecoder) dictOf(', 'func (d *repPQdecoder) compRec(',fn)
def vals(s):
    def fn(f):
        a='r := repPQnewRecs(cs.spec)'
        assert a in f
        return f.replace(a,a+"""
    // Keep early malformed-page allocation bounded. Growth still obeys the
    // original checked page-byte limit as each record is consumed.
    if w:=r.fixed;w>0 && k>0 && int64(k)<=d.lim.MaxPage/int64(w) {
        r.buf=make([]byte,0,min(64<<10,int64(k)*int64(w)))
    }""",1)
    return scope(s,'func (d *repPQdecoder) readValues(', 'func (d *repPQdecoder) dictOf(',fn)
put('io',exactIO(s));put('levels',layout(exactIO(s)));put('dict',dict(s));put('values',vals(s))
trim=vals(dict(layout(exactIO(s))))
put('trim',trim)

def parts(s):
    a=s.index('func repPQpageFinish(')
    b=s.index('// Port source: zeros3-z3/parquetz3/decode.go\n// Decode writes',a)
    repl="""type repPQsegParts [3][]byte

func (p repPQsegParts) size() int64 {
    return int64(len(p[0]))+int64(len(p[1]))+int64(len(p[2]))
}
func (p repPQsegParts) write(w io.Writer,a,z int64) error {
    for _,b:=range p {
        n:=int64(len(b))
        if a<n {
            if err:=repPQwriteExact(w,b[a:min(z,n)]);err!=nil {return err}
        }
        if z<=n {return nil}
        z-=n
        a=max(0,a-n)
    }
    return nil
}
func (p repPQsegParts) joined() []byte {
    if len(p[1])==0 && len(p[2])==0 {return p[0]}
    out:=make([]byte,0,p.size())
    for _,b:=range p {out=append(out,b...)}
    return out
}

// Produce independently held slices and verify their combined size before
// selecting the requested physical bytes. No partial segment is returned.
func repPQpageFinishParts(cp *repPQCompressor,j *repPQpageJob)(repPQsegParts,error) {
    s,rec,levels,values:=j.s,j.rec,j.levels,j.values
    p:=repPQsegParts{s.Hdr,nil,nil}
    if rec.ID==repPQCompNone {
        p[1],p[2]=levels,values
    } else if s.Page.Type==repPQPageDataV2 {
        var err error
        p[1]=levels
        p[2],err=cp.Replay(rec,values)
        if err!=nil{return repPQsegParts{},err}
    }else {
        body:=values
        if len(levels)>0 {
            body=append(append(make([]byte,0,len(levels)+len(values)),levels...),values...)
        }
        var err error
        p[1],err=cp.Replay(rec,body)
        if err!=nil{return repPQsegParts{},err}
    }
    n:=int64(len(p[1]))+int64(len(p[2]))
    if n!=int64(s.Page.Comp) {return repPQsegParts{},repPQrecipeErr("page payload is %d bytes, its header says %d",n,s.Page.Comp)}
    return p,nil
}

func repPQpageFinish(cp *repPQCompressor,j *repPQpageJob)([]byte,error) {
    p,err:=repPQpageFinishParts(cp,j)
    if err!=nil{return nil,err}
    return p.joined(),nil
}

func (d *repPQdecoder) segParts(si int)(repPQsegParts,error) {
    s:=&d.rec.Segs[si]
    switch s.Kind {
    case repPQSegFrame:
        return repPQsegParts{s.Frame},nil
    case repPQSegFrameComp:
        b,err:=d.fetch(s.Member,s.Len)
        return repPQsegParts{b},err
    case repPQSegOpaque:
        b,err:=d.fetch(s.Member,int64(s.Page.Comp))
        return repPQsegParts{s.Hdr,b},err
    }
    j,err:=d.pagePrep(si)
    if err!=nil{return repPQsegParts{},err}
    return repPQpageFinishParts(d.cp,j)
}

func (d *repPQdecoder) seg(si int)([]byte,error) {
    p,err:=d.segParts(si)
    if err!=nil{return nil,err}
    return p.joined(),nil
}

"""
    s=s[:a]+repl+s[b:]
    def dec(f):
        f=f.replace('b    []byte','list repPQsegParts',1)
        f=f.replace('err := repPQwriteExact(w,p.b[p.a:p.z])\n\t\tp.b = nil','err := p.list.write(w,p.a,p.z)\n p.list=repPQsegParts{}',1)
        f=f.replace('b, err := repPQpageFinish(repPQNewCompressor(repPQCodecNone, d.lim), j)','b, err := repPQpageFinishParts(repPQNewCompressor(repPQCodecNone, d.lim), j)',1)
        f=f.replace('p.b, p.err = b, err','p.list,p.err=b,err',1)
        f=f.replace('b, err := d.seg(si)','b, err := d.segParts(si)',1)
        f=f.replace('int64(len(b))','b.size()').replace('len(b), total','b.size(), total').replace('len(b), s.Total','b.size(), s.Total')
        f=f.replace('repPQwriteExact(w,b[a:z])','b.write(w,a,z)',1)
        return f
    return scope(s,'func repPQdecodeRange(', 'func repPQreplayWorkers(',dec)
def queue(s):
    def dec(f):
        f=f.replace('workers := repPQreplayWorkers()','workers := repPQreplayWorkers()\n var queued int64\n const capQueued=4<<20',1)
        f=f.replace('a, z int64','a, z int64\n cost int64',1)
        f=f.replace('q = q[1:]','queued-=q[0].cost\n q[0]=nil\n q = q[1:]',1)
        a=f.index('\t\t\tj.values, j.levels = bytes.Clone',f.index('if workers > 1'))
        f=f[:a]+'''            // Clones, pending compression inputs and pending output are
            // bounded per reader; oversized pages can still replay serially.
            cost:=int64(len(j.levels))+int64(len(j.values))+int64(len(j.rec.Cmds))+int64(len(j.rec.Zstd))+int64(len(j.rec.LZ4))+s.Total
            if cost>capQueued {
                if err:=drain(0);err!=nil{return d.stats,err}
                p,err:=repPQpageFinishParts(d.cp,j)
                if err!=nil{return d.stats,err}
                if p.size()!=s.Total{return d.stats,repPQrecipeErr("segment %d rebuilt as %d bytes, expected %d",si,p.size(),s.Total)}
                if err=p.write(w,a,z);err!=nil{return d.stats,err}
                continue
            }
            for queued+cost>capQueued {
                if err:=drain(len(q)-1);err!=nil{return d.stats,err}
            }
            queued+=cost
'''+f[a:]
        f=f.replace('p := &pending{a: a, z: z, done: make(chan struct{})}','p := &pending{a:a,z:z,cost:cost,done:make(chan struct{})}',1)
        return f
    return scope(s,'func repPQdecodeRange(', 'func repPQreplayWorkers(',dec)
put('parts',parts(trim));put('queue',queue(parts(trim)))

def sparse(s):
    i=s.index('type repPQdecoder struct')
    j=s.index('\n}',i)
    s=s[:j]+"""\n    narrow bool
    lazy *repPQnarrowState
"""+s[j:]
    i=s.index('func repPQnewDecoder(')
    s=s[:i]+"""type repPQnarrowState struct{
    firstCol int
    first repPQcolState
    more map[int]*repPQcolState
}
"""+s[i:]
    def init(f):
        f=f.replace('lim repPQLimits) *repPQdecoder','lim repPQLimits, narrow bool) *repPQdecoder',1)
        f=f.replace('repPQdecoder{activeCol: -1,','repPQdecoder{activeCol: -1, narrow:narrow,',1)
        f=f.replace('d.cols = make([]repPQcolState, len(rec.Cols))', 'if narrow { return d }; d.cols = make([]repPQcolState, len(rec.Cols))',1)
        q=f.index('\n}',f.index('return d\n'))
        return f[:q+2]+"""

// Only tiny ranges in wide tables use lazy state. The first data column
// is inline; larger ranges keep the sequential cursor array.
func (d *repPQdecoder) state(ci int)*repPQcolState {
    if !d.narrow {return &d.cols[ci]}
    c:=&d.rec.Cols[ci]
    init:=func()repPQcolState {
        return repPQcolState{dictSeg:-1,spec:repPQcolSpec{Phys:c.Phys,TypeLen:c.TypeLen,MaxDef:c.MaxDef}}
    }
    if d.lazy==nil {d.lazy=&repPQnarrowState{firstCol:ci,first:init()}}
    l:=d.lazy
    if ci==l.firstCol{return &l.first}
    if existing:=l.more[ci];existing!=nil{return existing}
    if l.more==nil{l.more=make(map[int]*repPQcolState)}
    x:=init()
    l.more[ci]=&x
    return &x
}
"""+f[q+2:]
    s=scope(s,'func repPQnewDecoder(', 'func (d *repPQdecoder) fetch(',init)
    def methods(f):
        return f.replace('&d.cols[ci]','d.state(ci)').replace('&d.cols[s.Col]','d.state(s.Col)').replace('&d.cols[d.activeCol]','d.state(d.activeCol)')
    s=scope(s,'func (d *repPQdecoder) position(', 'type repPQpageJob struct',methods)
    def decode(f):
        f=f.replace('d := repPQnewDecoder(rec, get, lim)\n','',1)
        p=f.index('\t// Pages whose compression')
        f=f[:p]+"""    narrow:=len(rec.Cols)>16 &&
        (lo+12>=len(rec.Segs) || rec.Segs[lo+12].Off>=end)
    d:=repPQnewDecoder(rec,get,lim,narrow)
"""+f[p:]
        return f
    return scope(s,'func repPQdecodeRange(', 'func repPQreplayWorkers(',decode)
put('sparse',sparse(trim))
put('sparse-parts',sparse(parts(trim)))
