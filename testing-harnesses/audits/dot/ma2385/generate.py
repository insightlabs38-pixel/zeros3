from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2375'/'generate.py'),str(p)],check=True)
s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('var ma2375Mode atomic.Uint32\nvar ma2375Merged atomic.Uint64\n\n','')
sub(' if ma2375Mode.Load()==1 && len(p.ranges)>1{',''' // A whole standalone object cannot share prefetch with another
 // logical pack. Avoid grouping allocations on that common path.
 bundled:=0
 if len(p.ranges)>1{
    for b:=range p.ranges{
        if b.side.Size!=b.side.ObjectSize{bundled++}
    }
 }
 if bundled>1{''')
sub('  for body,rs:=range p.ranges{','  for body,rs:=range p.ranges{\n   if body.side.Size==body.side.ObjectSize{continue}')
sub('    ma2375Merged.Add(1)\n','')
p.write_text(s)
