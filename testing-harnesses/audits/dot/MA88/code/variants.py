from pathlib import Path
s=Path("tmp/control/zeros3.go").read_text()
def put(v,out):
    p=Path("tmp",v,"zeros3.go");p.parent.mkdir(parents=True,exist_ok=True);p.write_text(out)
def scope(s,a,b,fn):
    i=s.index(a); j=s.index(b,i+len(a))
    return s[:i]+fn(s[i:j])+s[j:]
def compare(s):
    def fn(f):
        i=f.index("{"); j=f.index("\n}",i)
        return f[:i]+"""{ return bytes.Equal(a,b) }"""+f[j+2:]
    return scope(s,"func repPQsameBytes(","func (a *repPQAnalyzer) Chunk(",fn)
def hints(s):
    def analyze(f):
        old="res, err := repZSParse(bytes.NewReader(payload), &plain, &units, repZSOptions{repZSLimits: c.zstdLimits()})"
        assert f.count(old)==1
        return f.replace(old,"""bounds := c.zstdLimits()
        bounds.shortFrameHint = want
        res, err := repZSParse(bytes.NewReader(payload), &plain, &units, repZSOptions{repZSLimits: bounds})""",1)
    def replay(f):
        old="_, err := repZSReplay(w, skel, bytes.NewReader(units), bytes.NewReader(body), c.zstdLimits())"
        assert f.count(old)==1
        return f.replace(old,"""bounds := c.zstdLimits()
    bounds.shortFrameHint = int64(len(body))
    _, err := repZSReplay(w, skel, bytes.NewReader(units), bytes.NewReader(body), bounds)""",1)
    s=scope(s,"func (c *repPQCompressor) Analyze(","func (c *repPQCompressor) replayBrotliStream(",analyze)
    return scope(s,"func (c *repPQCompressor) replayZstd(","func (c *repPQCompressor) Replay(",replay)
def lz4only(s):
    def fn(f):
        a=f.index("case repPQCodecLZ4Raw:")
        b=f.index("body, seqs, err :=",a)
        return f[:a]+"case repPQCodecLZ4Raw:\n\t\t"+f[b:]
    return scope(s,"func (c *repPQCompressor) Analyze(","func (c *repPQCompressor) replayBrotliStream(",fn)
def verify(s):
    def fn(f):
        old="""\t\tvar out bytes.Buffer
\t\tif err := c.replayZstd(&out, rec, plain.Bytes()); err != nil || !bytes.Equal(out.Bytes(), payload) {"""
        assert f.count(old)==1
        return f.replace(old,"""        out := repPQMatchWriter{want: payload}
        if err := c.replayZstd(&out, rec, plain.Bytes()); err != nil || out.mismatch || out.n != len(payload) {""",1)
    i=s.index("func (c *repPQCompressor) Analyze(")
    s=s[:i]+"""// repPQMatchWriter streams a verified replay against its exact original
// payload without retaining another compressed page or changing error order.
type repPQMatchWriter struct { want []byte; n int; mismatch bool }

func (w *repPQMatchWriter) Write(p []byte)(int,error) {
    if len(p) > len(w.want)-w.n {
        w.mismatch = true
    } else {
        end:=w.n+len(p)
        w.mismatch = w.mismatch || !bytes.Equal(w.want[w.n:end],p)
        w.n=end
    }
    return len(p),nil
}

"""+s[i:]
    return scope(s,"func (c *repPQCompressor) Analyze(","func (c *repPQCompressor) replayBrotliStream(",fn)
put("compare",compare(s));put("lz4",lz4only(s));put("hint",hints(s));put("streamcheck",verify(s))
put("selected",verify(hints(lz4only(compare(s)))))

def cache(s, reuse_layout=False):
    start=s.index('type repPQChunkPlan struct')
    j=s.index('\n}',start)
    s=s[:j]+"""
    retainedPage []repPQPageCache
    cachedBytes int
"""+s[j:]
    j=s.index('type repPQChunkPlan struct')
    s=s[:j]+"""// A one-chunk cache for deterministic Zstd pages. The planned source
// must still be read again and match both verified receipts before use.
type repPQPageCache struct{
    header, payload [32]byte
    levels, values []byte
    compression repPQCompRec
}

const repPQTrialPageBytes = 2<<20
const repPQTrialPageCount = 256

"""+s[j:]
    start=s.index('func (a *repPQAnalyzer) readPage(')
    j=s.index('\n\tcp := a.comp(c.Codec)',start)
    old=s[start:j]
    assert 'repPQReadPayload(a.R, p)' in old
    s=s[:start]+"""func (a *repPQAnalyzer) readPage(c *repPQChunk, p *repPQPage, spec repPQcolSpec, payload []byte) (levels, values []byte, rec repPQCompRec, err error) {"""+s[j:]
    start=s.index('pass1 := plan.Pages == nil',s.index('func (a *repPQAnalyzer) chunkPass('))
    j=s.index('var d *repPQdict',start)
    s=s[:j]+"""if !pass1 {
        defer func() { plan.retainedPage=nil; plan.cachedBytes=0 }()
    }
    """+s[j:]
    i=s.index('\t\tlevels, values, rec, err := a.readPage(c, p, spec)',j)
    q=s.index('\n\t\tif err != nil {',i)
    s=s[:i]+"""        payload,err:=repPQReadPayload(a.R,p)
        var levels,values []byte
        var rec repPQCompRec
        var cached *repPQPageCache
        if err==nil && !pass1 && pi<len(plan.retainedPage) {
            r:=&plan.retainedPage[pi]
            if sha256.Sum256(hdr)==r.header && sha256.Sum256(payload)==r.payload {
                cached=r
                levels,values,rec=r.levels,r.values,r.compression
            }
        }
        if err==nil && cached==nil {
            levels,values,rec,err=a.readPage(c,p,spec,payload)
        }"""+s[q:]
    i=s.index('\n\t\tif pass1 {\n\t\t\tinfo.Comp.Cmds',q)
    s=s[:i]+"""\n        if pass1 && c.Codec==repPQCodecZstd && pi==len(plan.retainedPage) &&
            pi<repPQTrialPageCount && rec.ID==repPQCompZstd {
            want:=len(levels)+len(values)+len(rec.Zstd)+192
            if want<=repPQTrialPageBytes-plan.cachedBytes {
                item:=repPQPageCache{
                    header:sha256.Sum256(hdr),payload:sha256.Sum256(payload),
                    levels:bytes.Clone(levels),values:bytes.Clone(values),
                    compression:repPQCompRec{ID:rec.ID,Zstd:bytes.Clone(rec.Zstd)},
                }
                plan.retainedPage=append(plan.retainedPage,item)
                plan.cachedBytes+=want
            }
        }"""+s[i:]
    if reuse_layout:
        a=s.index('\t\t\tstd := repPQlayout{}',start)
        b=s.index('\n\t\t\tif p.Type == repPQPageDataV2 && (int64(p.Uncomp)',a)
        f=s[a:b]
        f=f.replace('info.Body = int64(len(lb) + len(vb))','info.Body = int64(len(lb) + len(vb))\n            levelSize=len(lb)')
        f="""            var levelSize int
            if cached!=nil && pi<len(plan.Pages) {
                // The page and payload are byte-identical and its parse has
                // used the same already proved dictionary. Reuse layout only.
                prior:=&plan.Pages[pi]
                info.Lay,info.Present,info.Mode,info.Body=prior.Lay,pc.present,repPQModeData,prior.Body
                levelSize=len(levels)
            } else {
"""+f+"""
            }"""
        s=s[:a]+f+s[b:]
        a=s.index('int(p.DefLen) != len(lb)',a)
        s=s[:a]+s[a:].replace('int(p.DefLen) != len(lb)','int(p.DefLen) != levelSize',1)
    return s

final=verify(hints(lz4only(compare(s))))
put("cache",cache(final))
put("layout-cache",cache(final,True))

def compactRing(s):
    def init(f):
        old='''m.head = make([]uint32, 1<<hb)
		m.prev = make([]uint32, size)'''
        assert old in f
        f=f.replace('if hint := repZSshortFrameHint(window, hint); hint > 0 {\n\t\tm.smallHeads = make(map[uint32]uint32, min(hint, 8192))\n\t\tm.prev = make([]uint32, hint)',
            'if short := repZSshortFrameHint(window, hint); short > 0 {\n\t\tm.smallHeads = make(map[uint32]uint32, min(short, 8192))\n\t\tm.prev = make([]uint32, short)',1)
        return f.replace(old,'''m.head = make([]uint32, 1<<hb)
        if hint>0 && hint<=64<<10 && int64(size)>=4*hint {
            // Keep dense hash buckets for small windows; only defer untouched
            // predecessor storage. The on-wire hash and ring masks stay put.
            m.prev=make([]uint32,hint)
        } else { m.prev = make([]uint32, size) }''',1)
    def expand(f):
        a=f.index('\tm.head =')
        b=f.index('\n\tprev :=',a)
        return f[:a]+'''    if m.smallHeads != nil {
        m.head = make([]uint32, 1<<m.hbits)
        for k,v:=range m.smallHeads { m.head[k]=v }
        m.smallHeads=nil
    }'''+f[b:]
    def advance(f):
        a=f.index('\tfor m.smallHeads')
        f=f[:a]+"""    if int64(len(m.prev))<int64(m.mask)+1 && limit>int64(len(m.prev)) {
        m.materialize()
    }
"""+f[a:]
        return f.replace('''		if slot >= uint32(len(m.prev)) {
			m.materialize()
			break
		}
''','',1)
    s=scope(s,'func repZSnewMatchModelHint(', 'func (m *repZSmatchModel) materialize(',init)
    s=scope(s,'func (m *repZSmatchModel) materialize(', 'func (m *repZSmatchModel) hash(',expand)
    return scope(s,'func (m *repZSmatchModel) advance(', 'func (m *repZSmatchModel) walk(',advance)
put('ring',compactRing(final))
put('ring-layout-cache',compactRing(cache(final,True)))

def headerProbe(s):
    def pages(f):
        a=f.index('\toff := c.Start')
        b="""    return f.pagesWithProbe(r,c,func(p *repPQPage,hdr,probe []byte)error{
        return fn(p,hdr)
    })
}

func (f *repPQFile) pagesWithProbe(r io.ReaderAt,c *repPQChunk,fn func(p *repPQPage,hdr,probe []byte)error) error {
"""
        f=f[:a]+b+f[a:]
        old='fn(p, win[:p.HdrLen])'
        assert old in f
        return f.replace(old,'fn(p, win[:p.HdrLen], win[p.HdrLen:])',1)
    def walk(f):
        f=f.replace('a.F.Pages(a.R, c, func(p *repPQPage, hdr []byte) error {','a.F.pagesWithProbe(a.R, c, func(p *repPQPage, hdr, probe []byte) error {',1)
        return f.replace('a.readPage(c, p, spec)','a.readPage(c, p, spec, probe)',1)
    def fetch(f):
        f=f.replace('p *repPQPage, spec repPQcolSpec)', 'p *repPQPage, spec repPQcolSpec, probe []byte)',1)
        assert 'payload, err := repPQReadPayload(a.R, p)' in f
        return f.replace('payload, err := repPQReadPayload(a.R, p)',"""payload := make([]byte,p.Comp)
    n := copy(payload,probe)
    if n<len(payload) {
        if err:=repPQreadFull(a.R,payload[n:],p.PayloadOff()+int64(n));err!=nil {
            // Fragmented ReaderAt implementations may require the original
            // complete page read. Do not substitute a partially filled buffer.
            if err=repPQreadFull(a.R,payload,p.PayloadOff());err!=nil { return nil,nil,rec,err }
        }
    }""",1)
    s=scope(s,'func (f *repPQFile) Pages(', 'func repPQReadPayload(',pages)
    s=scope(s,'func (a *repPQAnalyzer) chunkPass(', 'func repPQfeed(',walk)
    return scope(s,'func (a *repPQAnalyzer) readPage(', 'func repPQsameBytes(',fetch)
put('prefill', headerProbe(compactRing(final)))

def receiptOnly(s):
    # Same verified header and payload IDs, but no decoded bytes are retained.
    # Compressor analysis is still run on both passes for every codec.
    f=cache(s, True)
    a=f.index('type repPQPageCache struct')
    b=f.index('type repPQChunkPlan struct',a)
    f=f[:a]+'''type repPQPageCache struct { header, payload [32]byte }
const repPQTrialPageCount=128

'''+f[b:]
    f=f.replace('                levels,values,rec=r.levels,r.values,r.compression\n','',1)
    f=f.replace('if err==nil && cached==nil {','if err==nil {',1)
    a=f.index('        if pass1 && c.Codec==repPQCodecZstd')
    b=f.index('\n\t\tif pass1 {\n\t\t\tinfo.Comp.Cmds',a)
    f=f[:a]+'''        if pass1 && pi==len(plan.retainedPage) && pi<repPQTrialPageCount {
            plan.retainedPage=append(plan.retainedPage,repPQPageCache{sha256.Sum256(hdr),sha256.Sum256(payload)})
        }'''+f[b:]
    f=f.replace('    cachedBytes int\n','').replace('; plan.cachedBytes=0','')
    return f
put('layout-receipt', receiptOnly(compactRing(final)))

def snug(s):
    i=s.index('func repZSnewMatchModelHint(')
    s=s[:i]+"""// Known short decoded length is an allocation hint, not a different
// history extent. reserve always keeps the declared window and can grow.
func repZSshortBufferHint(hint int64) int64 {
    if hint>0 && hint<=64<<10 { return hint }
    return 0
}

"""+s[i:]
    for old,new in [
       ('p.hist.hint = repZSshortFrameHint(fh.window, p.lim.shortFrameHint)','p.hist.hint = repZSshortBufferHint(p.lim.shortFrameHint)'),
       ('hint: repZSshortFrameHint(fh.window, hint)','hint: repZSshortBufferHint(hint)'),
    ]:
        assert s.count(old)==1
        s=s.replace(old,new,1)
    return s
put('snug', snug(compactRing(final)))
put('snug-layout-cache',snug(compactRing(cache(final,True))))
