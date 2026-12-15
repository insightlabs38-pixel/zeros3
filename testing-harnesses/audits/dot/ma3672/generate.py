from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
one('func zipWrite(c *repCall,','var ma3672Mode int\n\nfunc zipWrite(c *repCall,')
i=s.index('func zipWrite(')
j=s.index('func zipSeekOf(',i)
p=s[i:j]
x='''		buf := make([]byte, hi-lo)
		if k, _ := plain.ReadAt(buf, s.plain+lo); int64(k) != hi-lo {'''
assert p.count(x)==1
p=p.replace(x,'''		buf := make([]byte, hi-lo)
		src:=plain
		if ma3672Mode&2!=0 && hi-lo>=zipAheadBytes {
			if ahead,ok:=plain.(*zipAhead);ok {src=ahead.ra}
		}
		if k, _ := src.ReadAt(buf, s.plain+lo); int64(k) != hi-lo {''')
s=s[:i]+p+s[j:]
i=s.index('func zipReadRange(')
j=s.index('// 16e4. Grouped',i)
p=s[i:j]
x='''		if za, ok := plain.(*zipAhead); ok && batch > 0 && segs[lo].plain < za.size {'''
assert p.count(x)==1
p=p.replace(x,'''		if seg:=&segs[lo]; ma3672Mode&1!=0 && hi-lo==1 && seg.kind==zipSegStored &&
			min(end,seg.out+seg.outLen)-max(off,seg.out)>=zipAheadBytes {
			if err:=clip(c,lo,w);err!=nil{return err}
			lo=hi
			continue
		}
		if za, ok := plain.(*zipAhead); ok && batch > 0 && segs[lo].plain < za.size {''')
b.write_text(s[:i]+p+s[j:])
