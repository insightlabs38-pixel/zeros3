#!/usr/bin/env python3
"""Synthetic work bound for grouping prepared root records, not a benchmark."""
import json
import random

def stock(ops, limit):
    total = visits = 0
    for i, (lead, records) in enumerate(ops):
        if i and lead and total:
            cost = 0
            for j in range(i, len(ops)):
                if j != i and ops[j][0]:
                    break
                cost += sum(ops[j][1])
                visits += len(ops[j][1])
            if total + cost > limit:
                return i, visits
        total += sum(records)
        visits += len(records)
    return len(ops), visits

def grouped(ops, limit):
    total = visits = start = 0
    while start < len(ops):
        i = start
        cost = 0
        while i < len(ops) and (i == start or not ops[i][0]):
            records = ops[i][1]
            for length in records:
                cost += length
                visits += 1
                if total and total + cost > limit:
                    return start, visits
            i += 1
        # A previous first submission already larger than the budget
        # also cuts at the next zero-record submission.
        if total and total + cost > limit:
            return start, visits
        total += cost
        start = i
    return len(ops), visits

def shape(rng, n, group, records, density):
    return [(i==0 or rng.random()<1/group,
             [rng.randrange(0, 128) for _ in range(rng.randrange(records+1))]
             if rng.random()<density else [])
            for i in range(n)]

def main():
    rng = random.Random(851)
    out = {}
    for lane, n, group, records, density, limit in (
        ('metadata-only', 512, 8, 0, 1, 16000),
        ('mostly-empty', 512, 6, 4, .05, 16000),
        ('record-dense', 512, 8, 16, 1, 160000),
        ('record-dense-small-budget', 512, 8, 16, 1, 16000),
        ('single-submission', 512, 10**12, 16, 1, 16000),
        ('uniform-small', 8, 2, 4, 1, 1024),
        ('mixed', 100, 5, 10, .50, 20000),
        ('oversize-first', 200, 30, 16, 1, 208),
    ):
        a = b = cuts = 0
        for _ in range(768):
            ops = shape(rng,n,group,records,density)
            p, x = stock(ops,limit)
            q, y = grouped(ops,limit)
            assert p == q and x >= y, (lane,p,q,x,y)
            a += x
            b += y
            cuts += p < n
        out[lane] = dict(cases=768, selected_cut=cuts, incumbent_records_visited=a, grouped_records_visited=b)
    for ops,cap in [([(True,[7]),(True,[])],3), ([(True,[]),(True,[9]),(True,[])],3),([],12),
                    ([(True,[4]),(False,[1]),(True,[0]),(True,[1])],5)]:
        assert stock(ops,cap)[0]==grouped(ops,cap)[0]
    print(json.dumps(dict(randomized=6144, extras=4, lanes=out),indent=2))
if __name__=='__main__':
    main()
