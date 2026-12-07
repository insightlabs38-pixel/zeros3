import sys,statistics,collections
for path in sys.argv[1:]:
    rows=collections.defaultdict(list); receipts=collections.Counter()
    runs=0; pass_ct=0
    for line in open(path):
        p=line.split()
        if line.startswith("round="):
            arm=p[1].split("=")[-1]
            runs+=1
        if line.startswith(("MA346_MAINT ","MA346_BENCH ")):
            rows[p[0],p[1],arm].append(tuple(map(int,p[2:])))
        if line.startswith("MA346_EQ "):
            receipts[line.rstrip()]+=1
        if line.rstrip()=="PASS":
            pass_ct+=1
    assert pass_ct==runs and len(receipts)==3
    assert all(n==runs for n in receipts.values()), receipts
    print(path.rsplit("/",1)[-1], runs, "matched verified receipts")
    for k,v in sorted(rows.items()):
        print(*k,len(v),*[round(statistics.median(c)) for c in zip(*v)])
    for receipt in sorted(receipts):
        print(receipt)
