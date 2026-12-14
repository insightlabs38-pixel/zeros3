from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
where='// loadAs is load for a served read'
assert s.count(where)==1
s=s.replace(where,'''var ma3125Mode atomic.Uint32
var ma3125ProbeHits atomic.Int64

func (c *authCtx) ma3125Program(k xdProgKey, decode func() (*xdProg,error))(*xdProg,error){
    if c.probeOnly && ma3125Mode.Load()==1{
        c.pc.mu.Lock()
        var p *xdProg
        if e:=c.pc.m[k];e!=nil{p=e.p}
        c.pc.mu.Unlock()
        if p!=nil{ma3125ProbeHits.Add(1)}
        return p,nil
    }
    return c.pc.loadAs(k,c.pcScan,c.tag,c.pcGen,c.agen,decode)
}

'''+where)
a='d.c.pc.loadAs(xdProgKey{d.progKey(), int32(i), 0}, d.c.pcScan, d.c.tag, d.c.pcGen, d.c.agen,'
b='d.c.ma3125Program(xdProgKey{d.progKey(), int32(i), 0},'
assert s.count(a)==1;s=s.replace(a,b)
a='b.c.pc.loadAs(xdProgKey{b.pkey, key.frame, key.seg}, b.c.pcScan, b.c.tag, b.c.pcGen, b.c.agen,'
b='b.c.ma3125Program(xdProgKey{b.pkey, key.frame, key.seg},'
assert s.count(a)==1;s=s.replace(a,b)
a='''	ctx.pc, ctx.pcGen = s.xdprogs, s.xdprogs.generation()
	ctx.pcScan = s.xdprogs.continues(sha, rng.start, rng.end+1)'''
b='''	ctx.pc, ctx.pcGen = s.xdprogs, s.xdprogs.generation()
    if !bg || ma3125Mode.Load()==0 {
        ctx.pcScan = s.xdprogs.continues(sha, rng.start, rng.end+1)
    } else if ma3125Mode.Load()==2 {
        ctx.pc=nil
    }'''
assert s.count(a)==1;s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
