import json
import random
import re
import sys
from pathlib import Path
from collections import OrderedDict

MB=1<<20

def replay(trace,cap,kind):
    hot=OrderedDict()
    cold=OrderedDict()
    ids=[]
    credits={}
    sizes={}
    hl,cl,used,hand=0,0,0,0
    requests=hits=hit_bytes=seen=turns=peak=0
    for key,size in trace:
        assert 0<size<=cap
        requests+=1;seen+=size
        if kind=='seeded':
            if key in hot:
                hits+=1;hit_bytes+=size
                hot.move_to_end(key)
            elif key in cold:
                hits+=1;hit_bytes+=size
                cl-=cold.pop(key)
                hot[key]=size;hl+=size
            elif hl+cl<cap and hl+size<=cap*3//4:
                hot[key]=size;hl+=size
            else:
                cold[key]=size;cl+=size
            while hl>cap*3//4:
                k,n=hot.popitem(last=False);hl-=n
                cold[k]=n;cl+=n
            while hl+cl>cap:
                _,n=cold.popitem(last=False);cl-=n;turns+=1
            used=hl+cl
            assert sum(hot.values())==hl and sum(cold.values())==cl and not hot.keys()&cold.keys()
        elif kind=='lru':
            if key in hot:
                hits+=1;hit_bytes+=size
                hot.move_to_end(key)
            else:
                while used+size>cap:
                    _,n=hot.popitem(last=False);used-=n;turns+=1
                hot[key]=size;used+=size
            assert used==sum(hot.values())
        else:
            if key in sizes:
                hits+=1;hit_bytes+=size
                credits[key]=2 if kind=='size_sieve' and size*requests<seen else 1
            else:
                while used+size>cap:
                    assert ids
                    if hand==len(ids):hand=0
                    k=ids[hand];turns+=1
                    if credits[k]:
                        credits[k]-=1;hand+=1
                    else:
                        ids.pop(hand)
                        credits.pop(k)
                        used-=sizes.pop(k)
                ids.append(key);sizes[key]=size;credits[key]=0;used+=size
            assert len(ids)==len(sizes)==len(credits) and used==sum(sizes.values())
        peak=max(peak,used)
        assert 0<=used<=cap
    return dict(requests=requests,hits=hits,hit_bytes=hit_bytes,demand_bytes=seen,examined=turns,peak_payload=peak)

def native(path):
    out={}
    for row in open(path):
        if 'MA3176_TRACE' not in row:continue
        d=dict(re.findall(r'(\w+)=([a-f\d]+)',row.split('MA3176_TRACE',1)[1]))
        n=int(d['arm'])
        a=out.setdefault(f'completed_curl_{n}',[])
        assert int(d['n'])==len(a)
        a.append((d['sha'],int(d['stored'])))
    assert len(out)==2 and all(len(v)==479 for v in out.values())
    return out

def held(seed,shape):
    r=random.Random(seed)
    sizes=[r.randint(24,240)*1024 for _ in range(280)]
    if shape=='repeat':
        ids=list(range(132))*4
    elif shape=='hot_scan':
        ids=[k for t in range(6) for k in [*range(32),*range(32+t*36,32+(t+1)*36)]]
    elif shape=='shift':
        ids=[k for t in range(8) for k in [*range(t*21,t*21+38),*range(180+t*11,180+(t+1)*11)]]
    else:raise ValueError(shape)
    return [(k,sizes[k]) for k in ids]

def main():
    fixtures=native(sys.argv[1])
    for shape in ('repeat','hot_scan','shift'):
        for seed in range(12):fixtures[f'{shape}_{seed}']=held(seed,shape)
    all={}
    for name,trace in fixtures.items():
        cell={}
        for mib in (8,12,16):
            cell[mib]={}
            for kind in ('lru','sieve','size_sieve','seeded'):
                cell[mib][kind]=replay(trace,mib*MB,kind)
        all[name]=cell
    prior=json.loads(Path(sys.argv[1]).with_name('reuse.json').read_text())
    for a in (0,1):
        for budget,cell in all[f'completed_curl_{a}'].items():
            r=prior[str(a)]['reuse'][str(budget)]
            lru=cell['lru']
            assert (r['model_hits'],r['model_saved_stored'])==(lru['hits'],lru['hit_bytes'])
    print(json.dumps(all,separators=(',',':')))
if __name__=='__main__':main()
