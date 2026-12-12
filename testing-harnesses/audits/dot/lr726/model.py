# LR726 simulator: parsed sidecar residency, not byte transport or CPU
from collections import OrderedDict
import argparse, json

def trace(nhot, nwhole, scenario):
    for _ in range(2):
        for k in range(nhot):
            yield 'span', k
    for rnd in range(3):
        for k in range(nwhole):
            yield 'whole', nhot+k+rnd*nwhole
            if scenario=='mixed' and k%4==0:
                yield 'span', (k*83+rnd*43)%nhot
        if scenario in ('mixed','return'):
            for k in range(nhot):
                yield 'span', k
        if scenario=='convert':
            for k in reversed(range(nwhole)):
                yield 'span', nhot+k+rnd*nwhole

def model(nhot,nwhole,cap,scenario,admit):
    dirs=OrderedDict()
    dicts=OrderedDict()
    used=0
    counts={k:0 for k in ('span-hit','span-miss','dict-hit','dict-miss','evict','parse-charge-sum')}
    for k,i in trace(nhot,nwhole,scenario):
        # Small size controls bracket average per-sidecar charge in MA2362.
        # They are model charges, not per-file measurements.
        size=(11422,16236,23614)[i%3]
        if k=='whole':
            if i in dicts:
                continue
            dicts[i]=None
            if len(dicts)>64:
                dicts.popitem(last=False)
        purpose='dict' if k=='whole' else 'span'
        if i in dirs:
            counts[purpose+'-hit']+=1
            dirs.move_to_end(i)
            continue
        counts[purpose+'-miss']+=1
        counts['parse-charge-sum']+=size
        if admit or k=='span':
            dirs[i]=size
            used+=size
            while used>cap and len(dirs)>1:
                _,n=dirs.popitem(last=False)
                used-=n
                counts['evict']+=1
    return {**counts,'bytes-held':used,'resident':len(dirs)}

if __name__=='__main__':
    a=argparse.ArgumentParser()
    a.add_argument('--cap-mib',type=int,default=32)
    a.add_argument('--hot',type=int,default=1200)
    a.add_argument('--whole',type=int,default=2600)
    p=a.parse_args()
    for name in ('return','mixed','convert'):
        for admission in (True,False):
            d=model(p.hot,p.whole,p.cap_mib<<20,name,admission)
            print(json.dumps(dict(scenario=name,dictionary_admitted=admission,**d),sort_keys=True))
