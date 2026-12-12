import collections,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
data=collections.defaultdict(dict)
for line in p.read_text().splitlines():
    if 'MA2417 row ' not in line:continue
    row=dict(x.split('=',1) for x in line.split('MA2417 row ',1)[1].split())
    k=int(row['rep']),row['clean']=='true'
    assert k not in data[row['lane']] and row['samples']=='64'
    data[row['lane']][k]=row
assert set(data)=={'dense-parts','sparse-parts','first-uploads','late-uploads'}
print('lane,old_p50_ns,clean_p50_ns,old_p95_ns,clean_p95_ns,paired_p50_ratio,paired_p95_ratio')
for l,rs in sorted(data.items()):
    assert set(rs)=={(r,m) for r in range(3) for m in (False,True)}
    fs=('p50_ns','p95_ns')
    vals=[int(statistics.median(int(rs[i,c][k]) for i in range(3))) for k in fs for c in (False,True)]
    ratios=[statistics.median(int(rs[i,True][k])/int(rs[i,False][k]) for i in range(3)) for k in fs]
    print(l,*vals,*(f'{r:.4f}' for r in ratios),sep=',')
