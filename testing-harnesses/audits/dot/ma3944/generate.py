from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (b *metadataTreeBuilder) flushLeaf(')
j=s.index('func (b *metadataTreeBuilder) add(',i)
x='b.dictionary, b.dictBytes = newNSDict(nil), 0'
p=s[i:j];assert p.count(x)==1
p=p.replace(x,'''b.dictBytes=0
    if ma3944Mode==0 || (ma3944Mode==2 && cap(b.dictionary.strs)>32) {
      b.dictionary=newNSDict(nil)
    }else{
      clear(b.dictionary.idx)
      clear(b.dictionary.strs)
      b.dictionary.strs=b.dictionary.strs[:0]
    }''')
b.write_text(s[:i]+p+s[j:])
