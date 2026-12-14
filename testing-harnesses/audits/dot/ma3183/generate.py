from pathlib import Path
import sys
p,out=map(Path,sys.argv[1:])
s=p.read_text()
def swap(a,b):
    global s
    if s.count(a)!=1:raise SystemExit(f"pinned marker changed: {a}")
    s=s.replace(a,b)
swap('\tactive atomic.Int64','''    active atomic.Int64
    // At most two live whole background delta contexts may add 4 MiB
    // of logical piece payload each. This is not a process memory limit.
    bgPieceExtra atomic.Int32''')
a=s.index('type authCtx struct')
b=s.index('func (s *Store) newAuthCtx()',a)
c=s[a:b]
mark='\tpieceCap   int64'
assert c.count(mark)==1
s=s[:a]+c.replace(mark,mark+'\n\tbgPieceExtra bool')+s[b:]
swap('func (c *authCtx) close() {\n\tc.pfwg.Wait()','''func (c *authCtx) close() {
    c.pfwg.Wait()
    if c.bgPieceExtra {
        c.s.auth.bgPieceExtra.Add(-1)
        c.bgPieceExtra=false
    }''')
swap('''	ctx.probeOnly = bg
	ctx.structuredRange = structuredRange
	ctx.prefetch =''','''    ctx.probeOnly = bg
    if bg && whole && rec.Form==authFormDelta && rec.Size>=16<<20{
        for n:=s.auth.bgPieceExtra.Load();n<2;n=s.auth.bgPieceExtra.Load(){
            if s.auth.bgPieceExtra.CompareAndSwap(n,n+1){
                ctx.pieceCap+=4<<20
                ctx.bgPieceExtra=true
                break
            }
        }
    }
    ctx.structuredRange = structuredRange
    ctx.prefetch =''')
out.write_text(s)
