#!/usr/bin/env python3
"""Model skipping intermediate history-overlay writes, not journal frames."""
from collections import Counter, defaultdict
import json
import random

def initial(keys):
    head = {k: (k+1000, 0) for k in range(keys) if k%3}
    old = {k: [(-(k+1), 0, "prior")] for k in range(keys) if k%4==0}
    return head, old

def reference(head, history, events):
    cur = head.copy()
    before = {k: v.copy() for k,v in history.items()}
    sequence, responses, hints = 0, [], []
    installs = 0
    for k, value, check in events:
        old = cur.get(k)
        if (check==1 and old is not None) or (check==2 and old is None):
            responses.append("conditional")
            continue
        if value is None and old is None:
            responses.append("noop")
            continue
        sequence += 1
        if old is not None:
            before.setdefault(k,[]).append((old[0],sequence,"delete" if value is None else "replace"))
            installs += 1
        if value is None:
            del cur[k]
        else:
            cur[k]=(value,sequence)
        hints.append((k,value))
        responses.append(sequence)
    return cur,before,responses,hints,installs

def plan(head, history, events):
    # Resolve preconditions, history, and journal order before applying.
    view = head.copy()
    output, results, journal = [], [], 0
    for k,value,check in events:
        old = view.get(k)
        allowed = check==0 or (check==1)==(old is None)
        if allowed and (value is not None or old is not None):
            journal += 1
            output.append((journal,k,value,old))
            if value is None:
                view.pop(k)
            else:
                view[k]=(value,journal)
            results.append(journal)
        else:
            results.append("noop" if allowed else "conditional")
    return output,results

def apply(head, history, events):
    output,results=plan(head,history,events)
    archived=defaultdict(list)
    cur=head.copy()
    hints=[]
    for seq,k,value,old in output:
        assert cur.get(k)==old
        if old is not None:
            archived[k].append((old[0],seq,"delete" if value is None else "replace"))
        if value is None:
            del cur[k]
        else:
            cur[k]=(value,seq)
        # Keep intermediate per-object side effects exact.
        hints.append((k,value))
    after=history.copy()
    for k,rows in archived.items():
        after[k]=history.get(k,[])+rows
    return cur,after,results,hints,len(archived)

def main():
    r=random.Random(852)
    results={}
    for shape, keys in [('equal-overwrites',1),('hot-set',8),('mixed',128),('spread',2048)]:
        c=Counter()
        for run in range(128):
            size=(16,80,256,512)[run%4]
            head,history=initial(keys)
            trace=[(r.randrange(keys),None if r.random()<.24 else i+1,r.choice((0,0,0,0,1,2))) for i in range(size)]
            for cut in (0,1,size//4,size//2,size-1,size):
                a=reference(head,history,trace[:cut])
                b=apply(head,history,trace[:cut])
                assert a[:4]==b[:4] and a[4]>=b[4],(shape,run,cut)
                c['exact_prefixes']+=1
                if cut==size:
                    c['accepted_frames']+=len(a[3])
                    c['stock_history_installs']+=a[4]
                    c['last_history_installs']+=b[4]
        results[shape]=dict(c)
    print(json.dumps(results,indent=2))
if __name__=='__main__':
    main()
