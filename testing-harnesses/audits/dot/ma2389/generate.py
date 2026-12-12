from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (p *rgWinPool) keepPlan(');z=s.index('// takePlan returns',a);q=s[a:z]
before='\tfor p.used+n > p.budget && p.evictOne(false) {'
after='''    // Trial: bound retained envelopes independently. A cache miss uses
    // the production exact re-encode, not a different solver option.
    if mode:=ma2389Mode.Load();mode==1||mode==3{
        ratio:=int64(16)
        if mode==3{ratio=32}
        cap:=p.budget/ratio
        charged:=n
        for k,e:=range p.m{
            if k.kind=='p'{charged+=e.cost}
        }
        if charged>cap{return}
    }
	for p.used+n > p.budget && p.evictOne(false) {'''
assert q.count(before)==1
p.write_text(s[:a]+'var ma2389Mode atomic.Uint32\n\n'+q.replace(before,after)+s[z:])
