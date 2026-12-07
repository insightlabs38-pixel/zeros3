import collections,pathlib,re,statistics,sys
print('pin\tcase\tbaseNS\tnativeNS\taliasNS\tnativeVsMid\tbaseVsAlias\tbaseBytes\tnativeBytes\tbaseAllocs\tnativeAllocs')
for p in sorted(pathlib.Path(sys.argv[1]).glob('pin-*')):
    data={}
    for a in ('base','native','alias'):
        data[a]=collections.defaultdict(list)
        s=(p/(a+'.log')).read_text()
        assert '--- PASS: TestMA588ExactPackMembership' in s and s.rstrip().endswith('PASS'),a
        for key,x,mem,allocs in re.findall(r'BenchmarkMA588NativePackIdentity/(\S+)\s+\d+\s+(\d+(?:\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',s):
            data[a][key].append((float(x),int(mem),int(allocs)))
    assert len(data['base'])==21 and data['base'].keys()==data['native'].keys()==data['alias'].keys()
    for k in data['base']:
        assert all(len(v[k])==5 for v in data.values())
        b,n,a=[tuple(map(statistics.median,zip(*data[o][k]))) for o in ('base','native','alias')]
        print(p.name,k,b[0],n[0],a[0],round(n[0]*2/(b[0]+a[0]),5),round(b[0]/a[0],5),b[1],n[1],b[2],n[2],sep='\t')
