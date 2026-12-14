from pathlib import Path
import sys
a,b,old=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func cdcCut(")
j=s.index("// cdcScan rolls",i)
clone=s[i:j].replace("func cdcCut(","func ma3320Cut(").replace("cdcScan(","ma3320Prefix(")
assert clone.count("ma3320Prefix(")==2
f=s.index("func (s *Store) ingestPipelinedTo(")
g=s.index("\nfunc ",f+1)
p=s[f:g]
start=p.index("{")
p=p[:start+1]+"\nma3320PipeStarts.Add(1)\n"+p[start+1:]
q='''\t\tb.cuts = b.cuts[:0]
\t\toff := 0'''
assert p.count(q)==1
p=p.replace(q,'''        b.cuts=b.cuts[:0]
        cut:=cdcCut
        if mode:=ma3320Mode.Load();mode>0&&ma3320Pick(b.buf[:filled],int(mode)){
            cut=ma3320Cut
            ma3320Selected.Add(1)
        }
        off:=0''')
q="n, scan, hash = cdcCut(d, scan, hash)"
assert p.count(q)==1
p=p.replace(q,"n, scan, hash = cut(d, scan, hash)")
s=s[:f]+p+s[g:]
x=old.read_text()
i=x.index("func prefixGate(");j=x.index("\nfunc eachKiB",i)
x=x[i:j].replace("prefixGate","ma3320Prefix")
s+="\nvar ma3320Mode,ma3320PipeStarts,ma3320Selected atomic.Int64\n"+clone+x+'''
func ma3320Pick(p []byte, need int)bool {
    if len(p)<64<<10{return false}
    hits:=0
    step:=len(p)/8
    for i:=range 8{
        at:=i*step
        q:=p[at:at+16]
        w:=uint64(q[0])*0x0101010101010101
        if binary.LittleEndian.Uint64(q[:8])==w&&binary.LittleEndian.Uint64(q[8:])==w{
            hits++
            if hits>=need{return true}
        }
    }
    return false
}
'''
b.write_text(s)
