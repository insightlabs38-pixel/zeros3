#!/usr/bin/env python3
"""Membership/work model. Counts descriptor visits, not ZeroS3 CPU."""
import csv
import hashlib
import random
import sys

def classic(packs, gone, doomed, retire):
    marks=set()
    visits=0
    for key in doomed:
        if key not in retire:
            continue
        for i,p in enumerate(packs):
            visits+=1
            if p==key and i not in gone:
                marks.add(i)
    return marks,visits

def inverted(packs, gone, doomed, retire):
    targets={key for key in doomed if key in retire}
    return {i for i,p in enumerate(packs) if p in targets and i not in gone},len(packs)

def main():
    r=random.Random(805)
    w=csv.writer(sys.stdout,lineterminator="\n")
    w.writerow(("pack_descriptors","planned_retire","effective","new_marks","existing_scan_visits","inverted_scan_visits"))
    for n in (128,4096,65536):
        # One physical pack ID may appear in multiple tiers. Repeated
        # descriptors in the same tier exercise all matching ordinal rows.
        packs=[(i%3,hashlib.sha256(str(i//3).encode()).digest()) for i in range(n)]
        packs[-1]=packs[0]
        gone=set(r.sample(range(n),n//9))
        for d in (1,2,8,32,128):
            doomed=[packs[i] for i in [0]+r.sample(range(1,n),d-1)]
            retire=set(doomed)-set(doomed[1::3])
            a,va=classic(packs,gone,doomed,retire)
            b,vb=inverted(packs,gone,doomed,retire)
            assert a==b
            assert not (a&gone)
            assert va==len(packs)*sum(p in retire for p in doomed)
            w.writerow((n,d,len(retire),len(a),va,vb))
    # Explicit semantic controls: revival removes a key from the retire
    # set, identical ID in another tier stays visible, old gone unchanged.
    p=[(0,b"p"),(1,b"p"),(0,b"p"),(2,b"q")]
    for f in (classic,inverted):
        assert f(p,{0},[(0,b"p"),(2,b"q")],{(0,b"p")})[0]=={2}
        assert f(p,{0},[],{})[0]==set()

if __name__=="__main__":
    main()
