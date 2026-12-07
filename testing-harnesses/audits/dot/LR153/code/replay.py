"""Replay native tree visit traces against frozen slab placement policies."""
from collections import OrderedDict, defaultdict
from dataclasses import dataclass
import argparse, csv, sys

BLOCK=4096
HEAD=16
RECT=40

@dataclass
class Trace:
    order: list
    lengths: dict

def read(path):
    shapes=defaultdict(lambda:defaultdict(list))
    lens=defaultdict(dict)
    for line in open(path):
        if line.startswith("LR148P "):
            _,shape,epoch,key,level,length,*_=line.split()
        elif line.startswith("LR153P "):
            _,shape,epoch,key,level,length=line.split()
        else:
            continue
        size=int(length)
        base=lens[shape]
        assert base.setdefault(key,size)==size
        shapes[shape][int(epoch)].append(key)
    return {name:Trace([rows[e] for e in sorted(rows)],lens[name]) for name,rows in shapes.items()}

def layout(t,policy,cap):
    births={}
    ranks={}
    final={}
    usage=defaultdict(int)
    mask=defaultdict(int)
    for ep,keys in enumerate(t.order):
        assert len(set(keys))==len(keys)
        for k, key in enumerate(keys):
            births.setdefault(key,ep)
            ranks.setdefault(key,k)
            final[key]=(ep,k)
            usage[key]+=1
            mask[key]|=1<<ep
    groups=defaultdict(list)
    for key in births:
        if policy=='hash':
            group=0
            sortkey=(key,)
        elif policy=='birth-hash':
            group=births[key]
            sortkey=(key,)
        elif policy=='walk':
            group=births[key]
            sortkey=(ranks[key],key)
        elif policy=='last':
            group=final[key][0]
            sortkey=(final[key][1],key)
        elif policy=='shared':
            group=usage[key]
            sortkey=(births[key],ranks[key],key)
        elif policy=='bitmap':
            group=mask[key]
            sortkey=(births[key],ranks[key],key)
        else:
            raise ValueError(policy)
        groups[group].append((sortkey,key))
    out=[]
    for group in sorted(groups):
        keys=[key for _,key in sorted(groups[group])]
        use=HEAD
        slab=[]
        for key in keys:
            add=RECT+t.lengths[key]
            if use+add>cap and slab:
                out.append(slab);slab=[];use=HEAD
            slab.append(key);use+=add
        if slab:out.append(slab)
    assert sum(map(len,out))==len(births)
    return out

def rounded(n):
    return (n+BLOCK-1)//BLOCK*BLOCK

def slab_cost(slab,lens,live,on_disk_holes):
    if not any(k in live for k in slab):return 0,0
    pos=HEAD+len(slab)*RECT
    start=None
    discarded=0
    def free(a,b):
        if a is None or not on_disk_holes:return 0
        return max(0,(b//BLOCK-(a+BLOCK-1)//BLOCK)*BLOCK)
    for key in slab:
        n=lens[key]
        if key in live:
            discarded+=free(start,pos)
            start=None
        elif start is None:
            start=pos
        pos+=n
    discarded+=free(start,pos)
    return rounded(pos)-discarded,discarded

def read_open(t,index,after,slots=8):
    fifo=OrderedDict()
    faults=switches=pages=span=0
    tail=None
    for wave in t.order[after:]:
        for k in wave:
            now=index[k]
            pages+=1
            span+=t.lengths[k]
            if now!=tail:switches+=1
            if now not in fifo:
                faults+=1;fifo[now]=None
                if len(fifo)>slots:fifo.popitem(last=False)
            tail=now
    return faults,switches,pages,span

def main():
    p=argparse.ArgumentParser()
    p.add_argument('traces',nargs='+')
    ns=p.parse_args()
    t={}
    for path in ns.traces:t.update(read(path))
    assert t
    w=csv.writer(sys.stdout,lineterminator='\n')
    w.writerow('shape,cap_kib,policy,expired,files,bytes,discarded,logical_raw,visits,fifo8_opens,sequential_transitions'.split(','))
    for shape,trace in sorted(t.items()):
        for cap_kib in (64,256,1024):
            for policy in ('hash','birth-hash','walk','last','shared','bitmap'):
                slabs=layout(trace,policy,cap_kib*1024)
                index={k:i for i,slab in enumerate(slabs) for k in slab}
                for e in range(len(trace.order)):
                    live={k for w in trace.order[e:] for k in w}
                    phys=holes=files=0
                    for slab in slabs:
                        n,d=slab_cost(slab,trace.lengths,live,True)
                        phys+=n;holes+=d;files+=int(n>0)
                    opens,sw,visits,raw=read_open(trace,index,e)
                    w.writerow([shape,cap_kib,policy,e,files,phys,holes,raw,visits,opens,sw])
if __name__=='__main__':
    main()

