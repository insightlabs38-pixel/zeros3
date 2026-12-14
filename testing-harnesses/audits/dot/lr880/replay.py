#!/usr/bin/env python3
"""Rebuild and bounded two-way merge, scored against a fresh exact oracle."""
import bisect
import collections
import hashlib
import json
import pathlib
import sys
import tarfile
from itertools import islice

P = pathlib.Path
ROOT = P(sys.argv[1]) if len(sys.argv)>1 else P(".")
paths = {}
for line in (ROOT/"lr874/archive-inputs.sha256").read_text().splitlines():
    digest, file = line.split()
    path = ROOT/file
    assert hashlib.sha256(path.read_bytes()).hexdigest() == digest
    with tarfile.open(path) as archive:
        paths[path.name] = {m.name.split("/",1)[1] for m in archive if m.isfile() and "/" in m.name}

def rows(names):
    return {(k,i) for k in names for i in range(1+(hashlib.sha256(k.encode()).digest()[0]<8))}

def kind(k,prefix,group):
    at=k.find(group,len(prefix)) if group else -1
    return (k[:at+1],-1) if at>=0 else None

def project(iterable,prefix,group,marker,limit):
    seen=None
    last=None
    page=[]
    for k,i in iterable:
        if not k.startswith(prefix):
            if k>prefix: break
            continue
        groupkey=kind(k,prefix,group)
        if groupkey is not None and (groupkey==seen or groupkey[0]<=marker[0]):
            last=(k,i)
            continue
        if len(page)==limit:return page,last,True
        if groupkey is not None:seen=groupkey
        page.append(groupkey if groupkey is not None else (k,i))
        last=(k,i)
    return page,None,False

def rank(x,marker,prefix):
    return max(bisect.bisect_right(x,marker),bisect.bisect_left(x,(prefix,-2)))

class View:
    def __init__(self, initial, cap):
        self.base=sorted(initial)
        self.delta={}
        self.cap=cap
        self.stats=collections.Counter()
        self.dirty=False
    def edit(self,row,present):
        self.stats["edits"]+=1
        if not self.cap:
            self.dirty=True
            return
        if self.dirty:return
        i=bisect.bisect_left(self.base,row)
        if (i<len(self.base) and self.base[i]==row)==present:self.delta.pop(row,None)
        elif row not in self.delta and len(self.delta)==self.cap:
            self.delta.clear()
            self.dirty=True
            self.stats["overflows"]+=1
        else:self.delta[row]=present
        self.stats["peak_edits"]=max(self.stats["peak_edits"],len(self.delta))
    def read(self, actual,q):
        p,g,m,l=q
        if self.dirty:
            self.stats["rebuilds"]+=1
            self.stats["rebuild_rows"]+=len(actual)
            self.base=sorted(actual)
            self.dirty=False
        add=sorted(x for x,v in self.delta.items() if v)
        self.stats["sorted_overlay_rows"]+=len(add)
        n=rank(self.base,m,p);a=rank(add,m,p)
        def merged():
            nonlocal n,a
            while n<len(self.base) or a<len(add):
                if n<len(self.base) and (a==len(add) or self.base[n]<add[a]):
                    x=self.base[n];n+=1
                    self.stats["base_rows"]+=1
                    if self.delta.get(x,True):yield x
                else:
                    x=add[a];a+=1;self.stats["added_rows"]+=1
                    yield x
        self.stats["queries"]+=1
        return project(merged(),p,g,m,l)

def run(family,left,right,policy):
    a,b=rows(paths[left]),rows(paths[right])
    actual=set(a);snap=sorted(a)
    views=[View(a,k) for k in (0,32,128)]
    edits=[(x,False) for x in a-b]+[(x,True) for x in b-a]
    edits.sort(key=lambda e:hashlib.sha256(repr(e).encode()).digest())
    cursor=iter(edits)
    prefix=collections.Counter(k.split("/")[0]+"/" for k,i in snap if "/" in k).most_common(1)[0][0]
    equal_id=next(x for x in snap if x[1]==0 and (x[0],1) in a)
    if policy=="one-per-page":
        batches=[list(islice(cursor,1)) for _ in range(128)]
    elif policy=="burst":
        batches=[edits] + [[] for _ in range(31)]
    elif policy=="same-tuple-toggle":
        target=snap[len(snap)//2]
        batches=[[(target,bool(j%2))] for j in range(128)]
    else:
        batches=[[] for _ in range(32)]
    dig=hashlib.sha256()
    for j,flux in enumerate(batches):
        for x,p in flux:
            (actual.add if p else actual.remove)(x)
            for v in views:v.edit(x,p)
        exact=sorted(actual)
        query=[("","",snap[(j*37)%len(snap)],32), (prefix,"/",("",-1),32), ("","",equal_id,32), ("","/",(prefix,-1),32)][j%4]
        p,g,m,l=query
        want=project(islice(exact,rank(exact,m,p),None),p,g,m,l)
        for v in views:assert v.read(actual,query)==want,(family,policy,j,v.cap)
        dig.update(repr(want).encode())
    return {"family":family,"policy":policy,"initial":len(a),"next":len(b),
            "known_release_edits":len(edits),"exact":dig.hexdigest(),
            "views":{str(v.cap):dict(v.stats) for v in views}}
for family,left,right in (("curl","curl-8.22.0.tar.gz","curl-8.24.0.tar.gz"),("libarchive","libarchive-3.8.7.tar.gz","libarchive-3.8.9.tar.gz")):
    for policy in ("stable","one-per-page","burst","same-tuple-toggle"):
        print(json.dumps(run(family,left,right,policy),sort_keys=True))
