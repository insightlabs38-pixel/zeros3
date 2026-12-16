"""Exact model of placement tier requests on validated DAGs, not Go timing."""
from collections import defaultdict
from itertools import product
from random import Random
import json,heapq

def independent(nodes, roots):
    out=defaultdict(int)
    visits=0
    for root, req in roots:
        todo=[root];seen=set()
        while todo:
            v=todo.pop()
            if v in seen:continue
            seen.add(v); visits+=1
            edges, chunks=nodes[v]
            for c in chunks:out[c]|=1<<req
            todo.extend(edges)
    return dict(out), visits

def masks(nodes, roots):
    pending=defaultdict(int);out=defaultdict(int)
    for root, req in roots:
        if not 0 <= root < len(nodes) or not 0 <= req < 3:raise ValueError
        pending[root]|=1<<req
    visited=edges_n=0
    for v in reversed(range(len(nodes))):
        bits=pending.get(v,0)
        if not bits:continue
        visited+=1
        edges,chunks=nodes[v]
        for ch in chunks:out[ch]|=bits
        for c in edges:
            if not 0<=c<v:raise ValueError("not in checked postorder")
            pending[c]|=bits;edges_n+=1
    return dict(out),visited,edges_n,len(nodes),len(pending)

def agenda(nodes, roots):
    pending={}; queue=[]; out=defaultdict(int); n=0
    def add(v,bits):
        if v not in pending:
            heapq.heappush(queue,-v);pending[v]=bits
        else:pending[v]|=bits
    for v,req in roots:
        if not 0<=v<len(nodes) or not 0<=req<3:raise ValueError
        add(v,1<<req)
    peak=len(queue)
    while queue:
        v=-heapq.heappop(queue);bits=pending.pop(v);n+=1
        bs,cs=nodes[v]
        for x in cs:out[x]|=bits
        for x in bs:
            if not 0<=x<v:raise ValueError("not in checked postorder")
            add(x,bits)
        peak=max(peak,len(queue))
    return dict(out),n,peak

def corpus(n,family,seed):
    r=Random(seed); nodes=[]
    for v in range(n):
        if family=='chain': ps=(() if v%9==0 else (v-1,))
        elif family=='shared':ps=tuple(set(r.randrange(min(v,max(1,n//8))) for _ in range(min(4,v))))
        else:ps=()
        nodes.append((ps,(v,v//3,v%13) if v%7 else ()))
    return nodes,r
def main():
    examined=0
    n=4
    pairs=[(i,j) for i in range(n) for j in range(i)]
    for mask in range(1<<len(pairs)):
        children=[[] for _ in range(n)]
        for e,(i,j) in enumerate(pairs):
            if mask&(1<<e):children[i].append(j)
        nodes=[(ch,(v,v%2)) for v,ch in enumerate(children)]
        for request in product(range(8),repeat=n):
            roots=[(v,k) for v,b in enumerate(request) for k in range(3) if b&(1<<k)]
            assert independent(nodes,roots)[0]==masks(nodes,roots)[0]==agenda(nodes,roots)[0]
            examined+=1
    rows=[]
    for n,f,mode in product([512,4096,65536],('leaf','chain','shared'),('sparse','wide','duplicate')):
        nodes,r=corpus(n,f,1054)
        roots=[(r.randrange(n) if mode!='duplicate' else n-1,r.randrange(3))
               for _ in range(16 if mode=='sparse' else 4096)]
        old,v=independent(nodes,roots);new,m,e,slots,p=masks(nodes,roots)
        q,heap_nodes,heap_peak=agenda(nodes,roots)
        assert old==new==q and heap_nodes==m
        rows.append(dict(nodes=n,shape=f,mode=mode,roots=len(roots),independent_visits=v,
                         propagation_visits=m,edges=e,roster_scan_slots=slots,pending=p,heap_peak=heap_peak,distinct_chunks=len(new)))
    for broken in [([((0,), (0,))],[(0,0)]),([((2,), (0,))],[(0,0)]),([(( -1,), (0,))],[(0,0)])]:
        for arm in (masks,agenda):
            try:arm(*broken);raise AssertionError("invalid postorder accepted")
            except ValueError:pass
    print(json.dumps(dict(exhaustive=examined,cases=rows),indent=2))
if __name__=='__main__':main()
