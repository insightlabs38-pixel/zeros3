from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func txnRedo(');j=s.index('// txnSharedWaits',i)
v=s[i:j]
p='var chain []byte\n\tfor _, v := range units[k:] {'
assert v.count(p)==1
v=v.replace(p,'''var chain []byte
    if ma3448ChainReserve.Load(){
        // The preceding immutable-unit loop already checked adjacency.
        size:=units[len(units)-1].end()-u.off
        if size>=64<<10 && uint64(size)<=uint64(^uint(0)>>1){
            chain=make([]byte,0,int(size))
        }
    }
    for _, v := range units[k:] {''')
k=s.index('// txnRedo runs')
b.write_text(s[:k]+'var ma3448ChainReserve atomic.Bool\n\n'+s[k:i]+v+s[j:])
