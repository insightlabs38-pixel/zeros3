"""Trace counterfactual only, based on strict local Git pack geometry."""
from bisect import bisect_right
from collections import OrderedDict, defaultdict
from pathlib import Path
from statistics import median
import hashlib
import random
import subprocess

base=Path(__file__).resolve().parent.parent
known={b'\x78\x9c',b'\x78\x01',b'\x78\x5e',b'\x78\xda'}
def soft_bytes(n):
    return max(1,(n.bit_length()+6)//7)

def parse_index(p,git,hs):
    raw=p.read_bytes()
    assert raw[:4]==b'PACK' and raw[-hs:]==(hashlib.sha1 if hs==20 else hashlib.sha256)(raw[:-hs]).digest()
    span=[]
    for row in subprocess.check_output(git+['verify-pack','-v',str(p.with_suffix('.idx'))],text=True).splitlines():
        a=row.split()
        if len(a) in (5,7) and len(a[0])==2*hs and a[3].isdigit() and a[4].isdigit():
            span.append((int(a[4]),int(a[3])))
    span.sort()
    n=len(span)
    assert n==int.from_bytes(raw[8:12],'big') and span[0][0]==12
    o={p:i for i,(p,s) in enumerate(span)}
    table=2+soft_bytes(int.from_bytes(raw[4:8],'big'))+soft_bytes(n)
    tail=len(raw)-hs
    spans=[]
    for i,(p,s) in enumerate(span):
        end=p+s
        assert end==(span[i+1][0] if i+1<n else tail)
        pos=p+1
        v=raw[p];kind=(v>>4)&7;size=v&15;shift=4
        while v&128:
            v=raw[pos];pos+=1;size|=(v&127)<<shift;shift+=7
        if kind==6:
            v=raw[pos];pos+=1;distance=v&127
            while v&128:
                v=raw[pos];pos+=1;distance=((distance+1)<<7)|(v&127)
            table+=soft_bytes(i-o[p-distance])
        elif kind==7:
            pos+=hs;table+=hs
        else:
            assert 1<=kind<=4
        table+=1+2*(raw[pos:pos+2] not in known)+soft_bytes(size)+1
        spans.append((pos,end))
    disk_table=soft_bytes(table)+table+soft_bytes(n)+sum(32+soft_bytes(b-a) for a,b in spans)
    return (len(raw),tail,disk_table+12*n+176,disk_table,
            sum(b-a for a,b in spans),spans,[b for a,b in spans])

def one_probe(o,p):
    _,tail,_,_,_,xs,ends=o
    assert p+4096<=tail
    i=bisect_right(ends,p)
    total=84 # explicit modeled per-request root/metadata overhead
    while i<len(xs) and xs[i][0]<p+4096:
        a,b=xs[i];total+=b-a;i+=1
    return total

def replay(objs,trace,budget,mode):
    held=OrderedDict();size=spent=peak=promoted=0;credits=defaultdict(int);last=-1;consecutive=0
    def place(i,kind,n):
        nonlocal size,peak
        if n>budget//2:return
        if i in held:size-=held.pop(i)[1]
        while size+n>budget:
            k,(_,v)=held.popitem(last=False)
            credits.pop(k,None)
            size-=v
        held[i]=kind,n
        size+=n
        peak=max(peak,size)
    for i,pos in trace:
        full,tail,plan,table,streams,*_=objs[i]
        seen=held.get(i)
        if last==i:consecutive+=1
        else:consecutive=1
        last=i
        if seen and seen[0]=='whole':continue
        if mode=='whole':
            spent+=streams+table+84
            place(i,'whole',full);continue
        charge=one_probe(objs[i],pos)
        credit=credits[i]+charge
        target=mode=='bytes' and credit>=streams or mode=='8-in-row' and consecutive>=8
        if full<=budget//2 and target:
            # Whole reconstruction serves this request itself; do not charge
            # the proposed narrow span twice. Charge original native table.
            spent+=streams+table+84
            place(i,'whole',full);promoted+=1;credits.pop(i,None)
        else:
            spent+=charge
            if not seen:
                spent+=table;place(i,'plan',plan)
            credits[i]=credit
    return spent,peak,promoted

for family in ('controlled','natural'):
    if family=='natural':
        pairs=[(base/'ma849/fixtures'/f'natural-{kind}-{form}.pack',
                ['git','-C',str(base/'ma849/tmp'/kind)],20)
               for kind in ('jq','nginx','curl') for form in ('ofs','ref')]
    else:
        pairs=[(base/'ma820/source/testing-harnesses/z3/gitz3/testdata'/f'{kind}-{form}.pack',['git'],20)
                for kind in ('git','libarchive') for form in ('ofs','ref')]
        pairs.extend((base/'ma842/fixtures'/f'{kind}-h256-{form}.pack',
                ['git','-C',str(base/'ma842/tmp'/kind)],32)
                for kind in ('git','libarchive') for form in ('ofs','ref'))
    objs=[parse_index(*x) for x in pairs]
    for n,o in zip(pairs,objs):
        probes=[one_probe(o,r*(o[1]-4096)//127) for r in range(128)]
        print("break-even",family,n[0].stem,"full_B",o[4],"warm_4k_p50",int(median(probes)),
              "promote_after_median",round(o[4]/median(probes),1))
    for shape in ('uniform','hot','burst12','rotate48','one'):
        for cap in (512<<10,2<<20,8<<20):
            result=defaultdict(list)
            for seed in range(11):
                rr=random.Random(3550+seed)
                trace=[]
                for j in range(192):
                    i=rr.randrange(len(objs))
                    if shape=='one':i=0
                    elif shape=='hot' and rr.randrange(100)<82:i=0
                    elif shape=='burst12':i=(j//12)%len(objs)
                    elif shape=='rotate48':i=(j//48)%len(objs)
                    trace.append((i,rr.randrange(objs[i][1]-4096+1)))
                vals={m:replay(objs,trace,cap,m) for m in ('whole','sparse','bytes','8-in-row')}
                for m,x in vals.items():
                    lower=min(vals['whole'][0],vals['sparse'][0])
                    result[m].append((x[0],x[1],x[2],x[0]/lower))
            print(family,shape,cap,*[(k,*[round(median(z[i] for z in v),3) for i in range(4)]) for k,v in result.items()])
