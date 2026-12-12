"""Show where adjacent descents are not a measure of reorder distance."""
import csv
import random
import sys


def counts(rows):
    n = len(rows)
    tree = [0] * (n + 1)
    inv = 0
    desc = 0
    for i, row in enumerate(rows):
        desc += i > 0 and row < rows[i - 1]
        p = row + 1
        le = 0
        j = p
        while j:
            le += tree[j]
            j -= j & -j
        inv += i - le
        while p <= n:
            tree[p] += 1
            p += p & -p
    assert sorted(rows) == list(range(n))
    return desc, inv


def cases(n):
    baseline = list(range(n))
    yield "ordered", baseline
    one = baseline.copy()
    one[n//2], one[n//2 - 1] = one[n//2 - 1], one[n//2]
    yield "adjacent swap", one
    yield "rotated halves", baseline[n//2:] + baseline[:n//2]
    for blocks in (4, 16, 64):
        rng = random.Random(n ^ blocks)
        width = n // blocks
        perm = list(range(blocks))
        rng.shuffle(perm)
        yield f"{blocks} shuffled runs", [v for p in perm for v in range(p*width,(p+1)*width)]
        yield f"{blocks} striped runs", [v for j in range(width) for v in range(j,n,width)]
    sample=baseline.copy()
    random.Random(n).shuffle(sample)
    yield "shuffle",sample


if __name__=="__main__":
    out=csv.writer(sys.stdout,lineterminator="\n")
    out.writerow(("shape","count","descents","inversions","pack_switches","descents_only_gate","pack_aware_gate"))
    for n in (8192,65536,262144):
        for label,rows in cases(n):
            d,i=counts(rows)
            w=n//64
            p=sum(a//w!=b//w for a,b in zip(rows,rows[1:]))
            out.writerow((label,n,d,i,p,n>=32768 and 8*d>=n,n>=32768 and d>0 and 8*max(d,p)>=n))
