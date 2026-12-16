import sys, subprocess, tempfile
from pathlib import Path
owner,out,stock,first=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4288-contained-') as t:
    direct=Path(t)/'input.go'
    subprocess.run([sys.executable,str(first),str(owner),str(direct),str(stock)],check=True)
    s=direct.read_text()
def repl(a,b,c=1):
    global s
    assert s.count(a)==c,(a,s.count(a))
    s=s.replace(a,b)
a=s.index('type repPQdecoder struct')
z=s.index('\n}',a)
frag=s[a:z]
assert '\n\tget' in frag
idx=frag.index('\n',frag.index('\n\tget')+1)
s=s[:a]+frag[:idx]+'\n\topaqueGet repPQGetter // read-only for an immediate bounded writer'+frag[idx:]+s[z:]
repl('''func (d *repPQdecoder) fetch(member int, want int64) ([]byte, error) {
	b, err := d.get(d.rec.Digests[member])''','''func (d *repPQdecoder) fetch(member int, want int64) ([]byte, error) {
	return d.fetchUsing(member,want,d.get)
}
func (d *repPQdecoder) fetchOpaque(member int, want int64) ([]byte, error) {
	if d.opaqueGet == nil {
		return d.fetch(member,want)
	}
	return d.fetchUsing(member,want,d.opaqueGet)
}
func (d *repPQdecoder) fetchUsing(member int, want int64, get repPQGetter) ([]byte,error) {
	b, err := get(d.rec.Digests[member])''')
repl('d.fetch(s.Member, int64(s.Page.Comp))','d.fetchOpaque(s.Member, int64(s.Page.Comp))',2)
old='func repPQdecodeRange(w io.Writer, rec *repPQRecipe, get repPQGetter, off, n int64, lim repPQLimits) (repPQRangeStats, error) {'
repl(old,old+'''
	return repPQdecodeRangeWithOpaque(w,rec,get,off,n,lim,nil)
}
func repPQdecodeRangeWithOpaque(w io.Writer, rec *repPQRecipe, get repPQGetter, off, n int64, lim repPQLimits, opaqueGet repPQGetter) (repPQRangeStats, error) {''')
a=s.index('func repPQdecodeRangeWithOpaque')
z=s.index('// repPQreplayTokens bounds',a)
body=s[a:z]
x='d := repPQnewDecoder(rec, get, lim)'
assert body.count(x)==1
s=s[:a]+body.replace(x,x+'\n\td.opaqueGet = opaqueGet')+s[z:]
a=s.index('func repSCParquetRangeTo(');z=s.index('func repSCsstRecipe(',a)
body=s[a:z]
x='return repPQDecodeRange(w, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredParquetLimits())'
assert body.count(x)==1
s=s[:a]+body.replace(x,'''lim := repStructuredParquetLimits()
	parsed, err := repPQParseRecipe(rec,lim)
	if err != nil {return repPQRangeStats{},err}
	return repPQdecodeRangeWithOpaque(w,parsed,c.structuredGet,off,n,lim,c.ma4288OpaqueView)''')+s[z:]
i=s.index('// The lab Bundle')
s=s[:i]+'''// ma4288OpaqueView returns an authenticated direct component for read-only,
 // synchronous range writing. Descriptors and alternative sources stay on the
 // old getter. Match stock's two size checks in this copy-only experiment.
func (c *repCall) ma4288OpaqueView(id [32]byte)([]byte,error){
	src,ok:=c.env.Src.(*storeRepSource)
	if !ma4288Mode.Load() || !ok || id==repEmptySHA || src.mem!=nil || src.missing!=nil || src.base!=nil || src.desc(id)!=nil {
		return c.structuredGet(id)
	}
	size,err:=src.Size(id)
	if err!=nil{return nil,err}
	if size<0 || size>32<<20 {return nil,errRepLimit}
	if c.declared==nil {
		c.declared=make(map[[32]byte]int64,len(c.Rep.Members))
		for i:=range c.Rep.Members {
			if m:=&c.Rep.Members[i];m.Role==repStored {c.declared[m.SHA]=m.Size}
		}
	}
	decl:=int64(-1)
	if n,ok:=c.declared[id];ok{decl=n}
	size,err=src.Size(id)
	if err!=nil{return nil,err}
	if size<0 || decl>=0 && size!=decl {
		return nil,fmt.Errorf("%w: %x is %d bytes, recipe says %d",errRepMismatch,id[:6],size,decl)
	}
	if cap:=c.env.Limits.norm().MaxWhole;size>cap{
		return nil,fmt.Errorf("%w: %x is %d bytes (cap %d)",errRepLimit,id[:6],size,cap)
	}
	if size==0{return c.structuredGet(id)}
	src.mu.Lock()
	defer src.mu.Unlock()
	payload,err:=src.chunk(id,-1)
	if err!=nil{return nil,fmt.Errorf("representation: reading %x: %w",id[:6],err)}
	if int64(len(payload))!=size {
		return nil,fmt.Errorf("%w: %x returned %d of %d bytes at %d",errRepShort,id[:6],len(payload),size,0)
	}
	ma4288ViewCalls.Add(1)
	return payload[:len(payload):len(payload)],nil
}

'''+s[i:]
out.write_text(s)
