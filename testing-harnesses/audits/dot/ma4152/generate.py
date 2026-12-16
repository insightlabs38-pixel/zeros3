from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (b *repBuilder) newSink(")
j=s.index("// repMemSink",i)
p=s[i:j]
old="return b.s.newPackSink(b.size)"
assert p.count(old)==1
p=p.replace(old,"""sink:=b.s.newPackSink(b.size)
        if ma4152CompressRep.Load()&&sink.comp==nil{sink.comp=newPackCompressor()}
        return sink""")
b.write_text(s[:i]+p+s[j:])
