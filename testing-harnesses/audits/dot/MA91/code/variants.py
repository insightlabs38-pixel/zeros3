from pathlib import Path
s=Path('tmp/control/zeros3.go').read_text()
def put(v,s):
    p=Path('tmp',v,'zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(s)
def scope(s,a,b,fn):
    i=s.index(a);j=s.index(b,i+len(a));return s[:i]+fn(s[i:j])+s[j:]
def caps(s):
    def meta(f):
        a='f.RowGroups = make([]repPQRowGroup, 0, min(n, 1024))'
        assert a in f
        f=f.replace(a,a+'\n remaining:=f.lim.MaxChunks',1)
        f=f.replace('f.parseRowGroup(r, i, &encodingLists)','f.parseRowGroup(r,i,remaining,&encodingLists)',1)
        f=f.replace('f.RowGroups = append(f.RowGroups, rg)','remaining-=len(rg.Chunks)\n f.RowGroups = append(f.RowGroups, rg)',1)
        return f
    def row(f):
        f=f.replace('idx int, lists','idx, remaining int, lists',1)
        a='if n > f.lim.MaxColumns {'
        i=f.index(a);j=f.index('\n\t\t\t}',i)
        f=f[:j+5]+"""
            if n>remaining {return repPQlimitErr("more than %d column chunks",f.lim.MaxChunks)}
"""+f[j+5:]
        return f
    return scope(scope(s,'func (f *repPQFile) parseMeta(', 'func repPQparseSchemaElem(',meta),'func (f *repPQFile) parseRowGroup(', 'func repPQparseChunk(',row)
def header(s):
    def parse(f):
        f=f.replace('lim = lim.norm()','''lim = lim.norm()
    if len(b)>lim.MaxHeader {b=b[:lim.MaxHeader]}
    capped:=len(b)==lim.MaxHeader''',1)
        a='if err != nil {\n\t\treturn nil, repPQwrapTC(err)'
        assert a in f
        return f.replace(a,'''if err != nil {
        if capped && errors.Is(err,repTCErrShort){return nil,repPQlimitErr("page header exceeds %d bytes",lim.MaxHeader)}
        return nil, repPQwrapTC(err)''',1)
    def scan(f):
        f=f.replace('win := make([]byte, 0, 512)','win := make([]byte, 0, min(512,f.lim.MaxHeader))',1)
        f=f.replace('want := 512','want := min(512,f.lim.MaxHeader)',1)
        f=f.replace('want = min(want*4, f.lim.MaxHeader)','''if want>f.lim.MaxHeader/4 {want=f.lim.MaxHeader} else {want*=4}''',1)
        return f
    return scope(scope(s,'func repPQParsePageHeader(', 'func (f *repPQFile) Pages(',parse),'func (f *repPQFile) Pages(', 'func repPQReadPayload(',scan)
def reuseCursor(s):
    def parse(f):
        a='r := repTCNewReader(b, lim.Thrift)'
        assert a in f
        f=f.replace(a,'''r:=repTCNewReader(b,lim.Thrift)
    return repPQparsePageCore(r,lim,capped)
}

func repPQparsePageCore(r *repTCReader,lim repPQLimits,capped bool)(*repPQPage,error) {''',1)
        return f
    def scan(f):
        f=f.replace('off := c.Start','off := c.Start\n   var cursor repTCReader\n thrift:=f.lim.Thrift.norm()',1)
        return f.replace('p, err = repPQParsePageHeader(win, f.lim)','''cursor=repTCReader{b:win,lim:thrift}
          p,err=repPQparsePageCore(&cursor,f.lim,len(win)==f.lim.MaxHeader)''',1)
    return scope(scope(s,'func repPQParsePageHeader(', 'func (f *repPQFile) Pages(',parse),'func (f *repPQFile) Pages(', 'func repPQReadPayload(',scan)
def probe(s,adaptive):
    def scan(f):
        # Source-specific warmth safety: a failed small probe first retries
        # the original 512B-sized request before declaring a reader failure.
        f=f.replace('off := c.Start','off := c.Start\n base:=min(512,f.lim.MaxHeader)\n hint:=min(128,f.lim.MaxHeader)',1)
        f=f.replace('win := make([]byte, 0, min(512,f.lim.MaxHeader))','win := make([]byte, 0, hint)',1)
        f=f.replace('want := min(512,f.lim.MaxHeader)','want := hint',1)
        a='if err := repPQreadFull(r, win, off); err != nil {\n\t\t\t\treturn err'
        assert a in f
        f=f.replace(a,'''if err := repPQreadFull(r, win, off); err != nil {
                if want<base && w<c.End-off {want=base;continue}
                return err''',1)
        if adaptive:
            f=f.replace('\t\toff = p.End()', '''        // The previous verified header gives a bounded hint, not a cap.
        hint=min(f.lim.MaxHeader,max(96,min(2048,p.HdrLen+32)))
        off = p.End()''',1)
        return f
    return scope(s,'func (f *repPQFile) Pages(', 'func repPQReadPayload(',scan)
for v,x in [('caps',caps(s)),('header',header(s)),('cursor',reuseCursor(header(s)))]:put(v,x)
core=reuseCursor(header(caps(s)))
put("core",core)
put("probe",probe(core,False))
put("adaptive",probe(core,True))

def lookahead(s):
    def scan(f):
        f=f.replace('win := make([]byte, 0, min(512,f.lim.MaxHeader))',
                    '''win := make([]byte, 0, min(512,f.lim.MaxHeader))
    loadedAt:=int64(-1)''',1)
        f=f.replace('var p *repPQPage\n\t\tfor {','''var p *repPQPage
        var hdr []byte
        if loadedAt>=0 && off>loadedAt && off-loadedAt<int64(len(win)) {
            nested:=win[off-loadedAt:]
            if len(nested)>f.lim.MaxHeader {nested=nested[:f.lim.MaxHeader]}
            cursor=repTCReader{b:nested,lim:thrift}
            next,err:=repPQparsePageCore(&cursor,f.lim,len(nested)==f.lim.MaxHeader)
            if err==nil {
                p=next
                hdr=nested[:p.HdrLen:p.HdrLen]
            } else if !errors.Is(err,repTCErrShort){return err}
        }
        for p==nil {''',1)
        a='if err == nil {\n\t\t\t\tbreak'
        assert a in f
        f=f.replace(a,'''if err == nil {
                loadedAt=off
                hdr=win[:p.HdrLen:p.HdrLen]
                break''',1)
        return f.replace('fn(p, win[:p.HdrLen])','fn(p,hdr)',1)
    return scope(s,'func (f *repPQFile) Pages(','func repPQReadPayload(',scan)
put('lookahead',lookahead(core))

def pageReuse(s):
    def parse(f):
        a='func repPQparsePageCore(r *repTCReader,lim repPQLimits,capped bool)(*repPQPage,error) {'
        assert a in f
        f=f.replace(a,'''func repPQparsePageCore(r *repTCReader,lim repPQLimits,capped bool)(*repPQPage,error) {
    p:=new(repPQPage)
    if err:=repPQparsePageInto(r,lim,capped,p);err!=nil{return nil,err}
    return p,nil
}

func repPQparsePageInto(r *repTCReader,lim repPQLimits,capped bool,p *repPQPage)error {''',1)
        i=f.index('func repPQparsePageInto(')
        a,b=f[:i],f[i:]
        b=b.replace('p := &repPQPage{IsComp: true}','*p = repPQPage{IsComp: true}',1)
        b=b.replace('return nil,','return ').replace('return p, nil','return nil')
        f=a+b
        return f
    def scan(f):
        a=f.index('\toff := c.Start')
        f=f[:a]+'''    return f.pagesBounded(r,c,fn,true)
}

// Encoder-only callers copy fields before returning. Public Pages preserves
// its independently held header structs; the transient path never shares
// its scratch pointer with externally retained page objects.
func (f *repPQFile) pagesBounded(r io.ReaderAt,c *repPQChunk,fn func(*repPQPage,[]byte)error,keepPage bool)error {
    var reusable repPQPage
'''+f[a:]
        f=f.replace('p,err=repPQparsePageCore(&cursor,f.lim,len(win)==f.lim.MaxHeader)', '''if keepPage {p=new(repPQPage)}else {p=&reusable}
          err=repPQparsePageInto(&cursor,f.lim,len(win)==f.lim.MaxHeader,p)''',1)
        return f
    s=scope(s,'func repPQParsePageHeader(','func (f *repPQFile) Pages(',parse)
    s=scope(s,'func (f *repPQFile) Pages(','func repPQReadPayload(',scan)
    def enc(f):
        a=f.index('a.F.Pages(a.R, c, func(')
        z=f.index('\n\t})',a)
        return (f[:a]+f[a:z].replace('a.F.Pages','a.F.pagesBounded',1)+f[z:]).replace('\n\t})','\n\t},false)',1)
    def opaque(f):
        f=f.replace('e.f.Pages(e.r, c, func(','e.f.pagesBounded(e.r, c, func(',1)
        i=f.index('\n\t})')
        return f[:i]+f[i:].replace('\n\t})','\n\t},false)',1)
    s=scope(s,'func (a *repPQAnalyzer) chunkPass(','func repPQfeed(',enc)
    return scope(s,'func (e *repPQencoder) opaque(','const (\n\trepPQTBoolean',opaque)
put('reuse-page',pageReuse(core))
p=probe(pageReuse(core),True)
assert p.count('min(2048,p.HdrLen+32)')==1
put('selected',p.replace('min(2048,p.HdrLen+32)','min(8192,p.HdrLen+32)',1))
def retryBase(s):
    def fn(f):
        f=f.replace('want := hint','want := hint\n canRetry := true',1)
        a='''if want<base && w<c.End-off {want=base;continue}
                return err
			}'''
        if a not in f:
            a='''if want<base && w<c.End-off {want=base;continue}
                return err
		}'''
        # The generated source still has its original tab indentation.
        marker='if want<base && w<c.End-off {want=base;continue}'
        assert marker in f
        f=f.replace(marker,'''if canRetry && w!=min(int64(base),c.End-off) {
                    want=base
                    canRetry=false
                    continue
                }''',1)
        k=f.index('var err error',f.index('if err := repPQreadFull'))
        f=f[:k]+'canRetry=false\n'+f[k:]
        return f
    return scope(s,'func (f *repPQFile) Pages(', 'func repPQReadPayload(',fn)
put('qualified',retryBase(p.replace('min(2048,p.HdrLen+32)','min(8192,p.HdrLen+32)',1)))
old=retryBase(p.replace('min(2048,p.HdrLen+32)','min(8192,p.HdrLen+32)',1))
assert old.count('var reusable repPQPage')==1 and old.count('p=&reusable')==1
put('final',old.replace('var reusable repPQPage','var reusable *repPQPage\n if !keepPage {reusable=new(repPQPage)}',1).replace('p=&reusable','p=reusable',1))
