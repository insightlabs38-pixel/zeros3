import pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1])
print('pin\tarm\tentries\tremoved\tscans\tvisits\tns\tbytes\tallocs\tused\tphysical')
proof={}
for p in sorted(root.glob('pin-*/*.log')):
    assert p.read_text().splitlines()[-1]=='PASS', p
    for n in (128,1024,4096):
        rows=[list(map(int,x)) for x in re.findall(fr'MA650 entries={n} removed=(\d+) scans=(\d+) visits=(\d+) elapsedNS=(\d+) bytes=(\d+) objects=(\d+) used=(\d+) physical=(\d+) exact=true',p.read_text())]
        assert len(rows)==3,p
        for x in rows:
            assert x[1]==(1 if p.stem=='cursor' else x[0])
            proof.setdefault(n,set()).add((x[0],*x[-2:]))
        print(p.parent.name,p.stem,n,*(int(statistics.median(col)) for col in zip(*rows)),sep='\t')
assert len(proof)==3 and all(len(v)==1 for v in proof.values())
