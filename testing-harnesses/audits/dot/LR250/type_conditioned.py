#!/usr/bin/env python3
"""A predeclared file-class dictionary experiment with fully priced cold reads."""
import bisect
import collections
import hashlib
import json
from pathlib import PurePosixPath
import random
import sys
from base_geometry import load, varlen
from native_zstd import compress, expand, p95, ver, cfree, dfree, cc, dd
from standalone_dict import trained
K=1024
CLASSES=('code','text','build')
CODE=set('.c .cc .cxx .cpp .h .hh .hpp .s .asm .go .rs .lua .py .sh .js .ts'.split())
TEXT=set('.md .txt .rst .html .xml .1 .2 .3 .4 .5 .6 .7 .8 .9 .man .in'.split())
BUILD=set('.cmake .mk .ac .am .m4 .yml .yaml .meson .ninja'.split())

def category(name):
    p=PurePosixPath(name.lower())
    if p.suffix in CODE:return 'code'
    if p.suffix in BUILD or p.name in ('makefile','cmakelists.txt','configure','meson.build'):return 'build'
    if p.suffix in TEXT or p.name in ('readme','license','copying','changes','changelog'):return 'text'
    return None

def training(prior, contents):
    choices={c:[] for c in CLASSES}
    for name,(lo,hi) in contents:
        key=category(name)
        if key:
            choices[key].extend(range(lo,hi-K+1,K))
    selected={}
    for k,v in choices.items():
        if len(v)>=100:
            selected[k]=b''.join(prior[i:i+K] for i in sorted(random.Random(250).sample(v,min(512,len(v)))))
    assert selected
    return selected

def main(args):
    assert len(args)%3==0
    for op,np,label in zip(args[::3],args[1::3],args[2::3]):
        old,_,_,oldfiles=load(op)
        new,_,starts,newfiles=load(np)
        train_data=training(old,oldfiles)
        window=min(3<<20, len(new)//2)&~((16*K)-1)
        assert window>=256*K
        def class_of(lo,hi):
            i=max(0,bisect.bisect_right(starts,lo)-1)
            bins=collections.Counter()
            for name,(a,b) in newfiles[i:]:
                if a>=hi:break
                k=category(name)
                if k and b>lo:bins[k]+=min(hi,b)-max(lo,a)
            if not bins:return None
            k,n=bins.most_common(1)[0]
            return k if 5*n>=3*(hi-lo) else None
        for cap in (512,1024,2048):
            pool={k:trained(v,cap) for k,v in train_data.items()}
            pool['global']=trained(b''.join(train_data[k]for k in CLASSES if k in train_data),cap)
            charge={}
            for k,d in pool.items():
                frame=compress(d)
                assert expand(frame,len(d))==d
                charge[k]=len(frame)+8+17
            for win in (0,1):
                for w in (4*K,16*K):
                    beg=window*win
                    plain=new[beg:beg+window]
                    x=[plain[j:j+w]for j in range(0,len(plain),w)]
                    raw=[compress(p)for p in x]
                    groups=[class_of(beg+j,beg+j+w)for j in range(0,len(plain),w)]
                    for strategy in ('matched-global','class-only','class-or-global'):
                        choices=[]
                        for i,p in enumerate(x):
                            g=groups[i]
                            ks=(['global'] if strategy=='matched-global' else
                                ([g] if strategy=='class-only' else [g,'global']))
                            options=[(None,raw[i],0)]
                            for k in ks:
                                if k not in pool: continue
                                z=compress(p,pool[k])
                                assert expand(z,len(p),pool[k])==p
                                tag=varlen(i+1)+2
                                if len(z)+tag<len(raw[i]):options.append((k,z,tag))
                            choices.append(options)
                        baseline=17+sum(8+len(p)for p in raw)
                        for budget in (1.,1.5,2.):
                            allowed=[]
                            for i,o in enumerate(choices):
                                allowed.append([t for t in o if t[0] is None or
                                    8+len(t[1])+t[2]+charge[t[0]]+17<=budget*(8+len(raw[i]))])
                            # At most four dictionaries beneath a declared policy. Price
                            # each active subset, including choosing no dictionary at all.
                            candidates=sorted({k for row in allowed for k,_,_ in row if k})
                            optimum=None
                            for mask in range(1<<len(candidates)):
                                keys={k for i,k in enumerate(candidates) if mask>>i&1}
                                picked=[min((o for o in opts if o[0] is None or o[0] in keys),
                                           key=lambda o:len(o[1])+o[2]) for opts in allowed]
                                used={k for k,_,_ in picked if k}
                                total=17+sum(8+len(p)+t for _,p,t in picked)+sum(charge[k]for k in used)+(17 if used else 0)
                                if optimum is None or total<optimum[0]: optimum=(total,picked,used)
                            total,picked,used=optimum
                            assert total<=baseline
                            r=random.Random(250)
                            cold,ind=[],[]
                            for _ in range(512):
                                start=r.randrange(0,len(plain)-4*K+1)
                                lo,hi=start//w,(start+4*K-1)//w+1
                                data=b''.join(expand(z,w,pool[k]if k else b'')for k,z,_ in picked[lo:hi])
                                assert data[start-lo*w:start-lo*w+4*K]==plain[start:start+4*K]
                                need={k for k,_,_ in picked[lo:hi]if k}
                                current=sum(8+len(p)+t for _,p,t in picked[lo:hi])+sum(charge[k]for k in need)+(17 if need else 0)
                                bb=sum(8+len(p)for p in raw[lo:hi])
                                assert current<=budget*bb
                                cold.append(current);ind.append(bb)
                            print(json.dumps(dict(family=label,window=win,window_B=window,width=w,
                               dict_cap_B=cap,policy=strategy,budget=budget,exact=512,native=ver().decode(),
                               independent_B=baseline,retained_B=total,cold_p95=p95(cold),independent_p95=p95(ind),
                               training_B={k:len(v)for k,v in train_data.items()},
                               active={k:dict(charged_B=charge[k],sha256=hashlib.sha256(pool[k]).hexdigest())for k in used},
                               classes=dict(collections.Counter(k or 'no-majority' for k in groups))),sort_keys=True))

if __name__=='__main__':
    try:
        main(sys.argv[1:])
    finally:
        cfree(cc);dfree(dd)
