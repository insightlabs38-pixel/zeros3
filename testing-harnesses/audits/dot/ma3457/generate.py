from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func txnRedo(');j=s.index('// txnSharedWaits',i)
v=s[i:j]
x='var chain []byte\n\tfor _, v := range units[k:] {'
assert v.count(x)==1
v=v.replace(x,'''var chain []byte
    // Adjacency was checked before reaching this point. Reserving
    // the checked range does not change the single redo write.
    if end:=units[len(units)-1].end();end>u.off{
        if size:=end-u.off;size>=64<<10&&uint64(size)<=uint64(^uint(0)>>1){
            chain=make([]byte,0,int(size))
        }
    }
    for _, v := range units[k:] {''')
b.write_text(s[:i]+v+s[j:])
