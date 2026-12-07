#!/usr/bin/env python3
"""Internal directory-fsync round model with at most one active fsync and one
collecting successor. 3/4 independent durable-file renames, single directory.
"""
from collections import deque

# state: submitted rename mask, active round, next round, active phase
# (0 open / 1 frozen / 2 persistence cut), durable names, success, error
def edges(st, mode, n):
    rd,a,b,ph,d,ok,err=st
    for i in range(n):
        mask=1<<i
        if not rd & mask:
            yield f"rename {i}", (rd|mask,a,b,ph,d,ok,err)
        elif not (a|b|ok|err)&mask:
            if ph==0 or mode=="late-join":
                yield f"join current {i}", (rd,a|mask,b,ph,d,ok,err)
            else:
                yield f"join next {i}", (rd,a,b|mask,ph,d,ok,err)
    if a and ph==0:
        yield "freeze joining set", (rd,a,b,1,d,ok,err)
    if ph==1:
        yield "directory persistence cut", (rd,a,b,2,d|rd,ok,err)
        yield "directory failure before cut", (rd,b,0,0,d,ok,err|a)
        if mode=="return-at-freeze":
            yield "complete at freeze", (rd,b,0,0,d,ok|a,err)
    if ph==2:
        yield "return success", (rd,b,0,0,d,ok|a,err)
        yield "return error after possible persistence", (rd,b,0,0,d,ok,err|a)

def model(n,mode):
    root=(0,0,0,0,0,0,0)
    hist={root:()}
    todo=deque([root])
    bad=[]
    transitions=0
    both=0
    while todo:
        st=todo.popleft()
        rd,a,b,ph,d,ok,err=st
        assert not (a&b or a&ok or a&err or b&ok or b&err or ok&err)
        assert (a|b|ok|err)&~rd==0
        if ok&~d:
            bad.append(hist[st])
        if ok and err:
            both+=1
        for op,edge in edges(st,mode,n):
            transitions+=1
            if edge not in hist:
                hist[edge]=hist[st]+(op,)
                todo.append(edge)
    return len(hist),transitions,len(bad),both,min(bad,key=len) if bad else ()

if __name__=="__main__":
    print("clients,policy,states,links,bad,success_and_failure")
    for n in [2,3,4]:
        for mode in ["exact","late-join","return-at-freeze"]:
            s,t,b,h,w=model(n,mode)
            print(n,mode,s,t,b,h,sep=",")
            if w:print("witness",w)
            assert (b==0)==(mode=="exact")
