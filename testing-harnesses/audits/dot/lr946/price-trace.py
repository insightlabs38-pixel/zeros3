"""Price bounded physical groups without allowing cross-call packing."""
from collections import Counter, defaultdict
from itertools import product
from pathlib import Path
import re
import sys
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'lr945'))
from planner import estimate, greedy, plans, proxy, shared, sum_bytes

LINE=re.compile(r"MA3866 trace family=(\w+) warm=(\w+) shape=([\w-]+) ordinal=(\d+) plain=(\d+) wire=(\d+) loose=(\d+)\s*(.*?)\s*$")
ATOM=re.compile(r"(\d+):(\d+)-(\d+)")

def read(path):
    seen=set()
    for line in Path(path).read_text().splitlines():
        m=LINE.search(line)
        if not m:
            continue
        fam,warm,shape,i,plain,wire,loose,tail=m.groups()
        b=int(wire)
        atoms=[]
        for s in tail.split(',') if tail else ():
            a=ATOM.fullmatch(s)
            assert a,s
            pack,lo,hi=map(int,a.groups())
            assert hi>lo
            atoms.append((lo,hi,pack))
        assert sum(z-a for a,z,_ in atoms)==b
        assert int(plain)>0
        k=fam,warm,shape,int(i)
        assert k not in seen,k
        seen.add(k)
        yield fam,warm,shape,atoms,b,int(loose)
    assert seen,'no traces'

def main(path):
    skip=Counter()
    hist=Counter()
    by=defaultdict(Counter)
    # byte units converted to KiB only for reporting; rate is B/ms below.
    for fam,warm,shape,atoms,wire,loose in read(path):
        key=(fam,warm,shape)
        a=by[key]
        a['calls']+=1
        a['observed_wire']+=wire
        a['unpacked']+=loose
        a['events']+=len(atoms)
        unique=sorted(set(atoms),key=lambda x:(x[2],x[0]))
        a['same_call_repeat']+=len(atoms)-len(unique)
        assert all(b[0]>=a[1] or a[2]!=b[2] for a,b in zip(unique,unique[1:]))
        # Treat each pack separately; don't compare offsets in distinct files.
        gr=defaultdict(list)
        for z in unique:
            gr[z[2]].append(z)
        for pack, seq in sorted(gr.items()):
            if any(hi-lo>256*1024 for lo,hi,_ in seq):
                skip['oversized_record_groups']+=1
                continue
            if not 2<=len(seq)<=10:
                skip['singleton' if len(seq)==1 else 'large_group']+=1
                if len(seq)>10:
                    a['large_pack_groups']+=1
                    feasible=[l1-h0 for (l0,h0,_),(l1,h1,_) in zip(seq,seq[1:])
                              if h1-l0<=256*1024]
                    for cap in (0,16*1024,64*1024):
                        a['large_pair_gaps_%d'%cap]+=sum(g<=cap for g in feasible)
                continue
            a['small_multi_record_groups']+=1
            plain=tuple((l,h) for l,h,_ in seq)
            for e in (0,16*1024,64*1024):
                qs=list(plans(seq,maxspan=256*1024,maxextra=e))
                assert plain in qs
                hist['eligible_cells']+=1
                hist['groups_with_merge_option']+=len(qs)>1
                for p,rtt,rate in product((1,2,4),(2,10),(4*1024,64*1024)):
                    select=lambda f:min(qs,key=lambda q:(round(f(q),9),sum_bytes(q),len(q),q))
                    ref=select(lambda q:shared(q,p,rtt,rate))
                    finite=select(lambda q:proxy(q,p,rtt,rate))
                    g=greedy(seq,maxspan=256*1024,maxextra=e,gap=16*1024)
                    floor=select(lambda q:estimate(q,p,rtt,rate))
                    speed=[shared(q,p,rtt,rate) for q in (plain,g,finite,floor,ref)]
                    lab=(p,e)
                    hist[lab,'cases']+=1
                    hist[lab,'oracle>1%vSeparate']+=speed[4]*1.01<speed[0]
                    hist[lab,'fixed>1%slower']+=speed[1]>speed[0]*1.01
                    hist[lab,'proxy>1%slower']+=speed[2]>speed[0]*1.01
                    hist[lab,'floor>1%slower']+=speed[3]>speed[0]*1.01
    for lab,x in sorted(by.items()):
        print(lab,dict(x))
    print("not in small plan model:",dict(skip))
    print({str(k):v for k,v in hist.items()})

if __name__=='__main__':
    main(sys.argv[1])
