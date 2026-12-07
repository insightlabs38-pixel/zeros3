import argparse
import csv
import sys
from collections import OrderedDict
from replay153 import HEAD,RECT,layout,read,read_open,slab_cost

def choose(t,policy,cap):
    if policy in ('hash','walk','shared'):
        return layout(t,policy,cap)
    first={}
    for ep,keys in enumerate(t.order):
        for pos,k in enumerate(keys):
            first.setdefault(k,(ep,pos))
    bypos=policy=='soft-coordinate'
    order=sorted(first,key=lambda k: ((first[k][1],first[k][0]) if bypos else first[k],k))
    out=[]
    slab=[]
    total=HEAD
    for k in order:
        add=RECT+t.lengths[k]
        if slab and total+add>cap:
            out.append(slab)
            slab=[];total=HEAD
        slab.append(k)
        total+=add
    if slab:out.append(slab)
    if policy=='fit-guard' and len(layout(t,'hash',cap))>8:
        return layout(t,'walk',cap)
    return out

def run(t,cap,policy):
    slabs=choose(t,policy,cap)
    index={k:i for i,slab in enumerate(slabs) for k in slab}
    assert index.keys()==t.lengths.keys()
    assert sum(map(len,slabs))==len(index)
    for e in range(len(t.order)):
        live={k for w in t.order[e:] for k in w}
        physical=0
        files=0
        for slab in slabs:
            n,_=slab_cost(slab,t.lengths,live,True)
            physical+=n;files+=int(n>0)
        opens,switches,visits,raw=read_open(t,index,e)
        yield e,files,physical,opens,switches,visits,raw

def main():
    p=argparse.ArgumentParser()
    p.add_argument('traces',nargs='+')
    a=p.parse_args()
    t={}
    for path in a.traces:
        part=read(path)
        assert not set(t).intersection(part)
        t.update(part)
    w=csv.writer(sys.stdout,lineterminator='\n')
    w.writerow(('shape','cap_kib','policy','expired','files','bytes','opens','switches','visits','raw'))
    for s,x in sorted(t.items()):
        for cap_kib in (64,256,1024):
            for p in ('hash','walk','shared','soft-birth','soft-coordinate','fit-guard'):
                for row in run(x,cap_kib*1024,p):
                    w.writerow((s,cap_kib,p,*row))
if __name__=='__main__':
    main()
