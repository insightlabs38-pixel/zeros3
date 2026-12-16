"""Keep stock decoder except for unneeded allocations at a read-only boundary."""
from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func repPQnewDecoder(")
j=s.index("// fetch",i) if "// fetch" in s[i:s.index("func (d *repPQdecoder) fetch",i)] else s.index("func (d *repPQdecoder) fetch",i)
p=s[i:j]
old='''d := &repPQdecoder{activeCol: -1, rec: rec, lim: lim.norm(), cp: repPQNewCompressor(repPQCodecNone, lim)}
	d.get = get
	d.cols = make([]repPQcolState, len(rec.Cols))'''
new='''d := &repPQdecoder{activeCol: -1, rec: rec, lim: lim.norm(),get:get}
    if ma4142Mode&2==0{d.cp=repPQNewCompressor(repPQCodecNone,lim)}
    if ma4142Mode&1==0{d.ma4142InitCols()}
    return d
}
func (d *repPQdecoder) ma4142InitCols(){
    if d.cols!=nil{return}
    rec:=d.rec
    d.cols = make([]repPQcolState, len(rec.Cols))'''
assert p.count(old)==1
p=p.replace(old,new)
assert p.count("\n\treturn d\n}")==1
p=p.replace("\n\treturn d\n}","\n}")
s=s[:i]+p+s[j:]
x="func (d *repPQdecoder) pagePrep(si int) (*repPQpageJob, error) {"
assert s.count(x)==1
s=s.replace(x,x+"\n    d.ma4142InitCols()")
x="return repPQpageFinish(d.cp, j)"
assert s.count(x)==1
s=s.replace(x,"if d.cp==nil{d.cp=repPQNewCompressor(repPQCodecNone,d.lim)}\n    "+x)
b.write_text(s)
