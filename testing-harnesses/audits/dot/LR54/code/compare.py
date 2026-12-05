import collections,csv,sys
rd=lambda p:list(csv.DictReader(open(p),delimiter='\t'))
gs=rd(sys.argv[1]); zs=rd(sys.argv[2])
cells=collections.defaultdict(dict)
for r in gs+zs:
 f,b=r['file'],int(r['block']);cells[f,b][r['mode']]=r
family=lambda x:x.split('-')[0].split('.')[0]
def s(row): return int(row['stored_B'])
def bsg(rows,allowed):return min((r for k,r in rows.items() if k in allowed),key=s)
tag=collections.defaultdict(list)
for (f,g),t in sorted(cells.items()):
 if family(f)=='control' or 'bss-zstd' not in t or 'adaptive-sampled' not in t:continue
 tag[family(f),g].append(t)
 if g==16384 and family(f)!='weights':
  print(f,*(f"{k}={s(t[k])}" for k in ('bss-zstd','decimal-for','decimal-routes','adaptive-sampled')),
   'best=',bsg(t,t)['mode'])
print('family\tblock\tfiles\traw\tzstdBest\tdecimalFOR\troutes\tsampled\toracleGo\tallBest')
for (f,g),tt in tag.items():
  summed=lambda k:sum(s(t[k]) for t in tt)
  orc=lambda k:sum(s(bsg(t,k(t))) for t in tt)
  print(f,g,len(tt),summed('raw'),orc(lambda t:[k for k in t if '-zstd' in k]),summed('decimal-for'),
    summed('decimal-routes'),summed('adaptive-sampled'),summed('adaptive-oracle'),orc(lambda t:t),sep='\t')
