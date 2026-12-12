import argparse,collections,csv,pathlib,statistics,sys
p=argparse.ArgumentParser()
p.add_argument('file',nargs='?',type=pathlib.Path,default=pathlib.Path(__file__).parent/'raw/native.log')
g=collections.defaultdict(dict)
for line in p.parse_args().file.read_text().splitlines():
    if 'MA2420 row ' not in line: continue
    d=dict(x.split('=') for x in line.split('MA2420 row ',1)[1].split())
    a,k=(int(d['n']),int(d['marker'])),int(d['rep'])
    assert k not in g[a] and d['count']=='256'
    g[a][k]=d
assert set(g)=={(n,m) for n in [96,127,129,257,1024] for m in [4444,9200]}
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('parts','marker',*(f'{m}_{q}_ns' for q in ['p50','p95','p99'] for m in ['stock','clean']),
            'p50_ratio','p95_ratio','p99_ratio','p95_clean_slower_count'))
for a,reps in sorted(g.items()):
    assert set(reps)==set(range(5))
    r=list(reps.values())
    qs=['p50','p95','p99']
    w.writerow((*a,*(int(statistics.median(int(v[f'{m}_{q}']) for v in r)) for q in qs for m in ['stock','clean']),
                *(round(statistics.median(int(v[f'clean_{q}'])/int(v[f'stock_{q}']) for v in r),4) for q in qs),
                sum(int(v['clean_p95'])>int(v['stock_p95']) for v in r)))
