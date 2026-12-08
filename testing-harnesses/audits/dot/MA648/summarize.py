import collections, pathlib, re, statistics, sys
root=pathlib.Path(sys.argv[1])
print("pin\tarm\tfiles\tphysical\tns\tdir_ns\tstat_ns\tbytes\tallocs\trows")
byset=collections.defaultdict(set)
for p in sorted(root.glob("pin-*/*.log")):
    assert p.read_text().splitlines()[-1]=="PASS",p
    out=collections.defaultdict(list)
    for raw in p.read_text().splitlines():
        m=re.search(r"MA648 files=(\d+) physical=(\d+) ns=\[([\d ]+)\] dirNS=\[([\d ]+)\] receiptNS=\[([\d ]+)\] alloc=\[([\d ]+)\] objects=\[([\d ]+)\] exact=true$",raw)
        if not m:continue
        n,phys=map(int,m.groups()[:2])
        row=tuple(tuple(int(j) for j in x.split()) for x in m.groups()[2:])
        assert all(len(j)==6 for j in row)
        out[n].append((phys,*row))
        byset[n].add(phys)
    assert sorted(out)==[128,4096,12288],p
    for n,rows in sorted(out.items()):
        assert len(rows)==2
        medians=[int(statistics.median(x for k in rows for x in k[j])) for j in range(1,6)]
        print(p.parent.name,p.stem,n,rows[0][0],*medians,len(rows)*6,sep="\t")
assert len(byset)==3 and all(len(j)==1 for j in byset.values())
