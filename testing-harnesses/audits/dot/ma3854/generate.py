from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('type exeTables struct');hi=s.index('\n}',lo)
s=s[:hi]+'\n\texceptionOffsets []int64 // small serving-only hint, in wire order'+s[hi:]
lo=s.index('func (t *exeTables) exeRestore(');hi=s.index('// exeUnitTable',lo)
p=s[lo:hi]
x='\tlim := min(base+int64(len(buf)), r.size)'
assert p.count(x)==1
p=p.replace(x,x+'''
    checkException:=len(t.except)>0
    if checkException && len(t.exceptionOffsets)==len(t.except) {
      ex:=t.exceptionOffsets
      j:=sort.Search(len(ex),func(i int) bool{return ex[i]>=r.off+p})
      checkException=j<len(ex)&&ex[j]<r.off+lim
    }''')
x='if t.except[r.off+slot] {'
assert p.count(x)==1
s=s[:lo]+p.replace(x,'if checkException && t.except[r.off+slot] {')+s[hi:]
lo=s.index('func exeParseTables(');hi=s.index('// encodeExe builds',lo)
p=s[lo:hi]
x='\tprev := int64(0)\n\tfor i := uint64(0); i < ne; i++ {'
assert p.count(x)==1
p=p.replace(x,'''    if ne>0 && ne<=16 {t.exceptionOffsets=make([]int64,0,ne)}
'''+x)
x='\t\tt.except[prev] = true'
assert p.count(x)==1
s=s[:lo]+p.replace(x,x+'\n\t\tif t.exceptionOffsets!=nil {t.exceptionOffsets=append(t.exceptionOffsets,prev)}')+s[hi:]
x='int64(len(t.except))*40+int64(len(tb))'
assert s.count(x)==1
b.write_text(s.replace(x,'int64(len(t.except))*40+8*int64(cap(t.exceptionOffsets))+int64(len(tb))'))
