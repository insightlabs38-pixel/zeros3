import pathlib,re,statistics,sys,collections
p=pathlib.Path(sys.argv[1]);counts=collections.defaultdict(set)
keys=['proofGET','proofBytes','writes','evicts','limitUsed','warmGET','warmBytes','hits']
print('pin\tarm\tfamily\tdisk\tremoteSpan\tactive\t'+'\t'.join(keys))
for f in sorted(p.glob('pin-*/*.log')):
 assert f.read_text().splitlines()[-1]=='PASS',f
 rows=collections.defaultdict(list)
 for l in f.read_text().splitlines():
  if 'LR320 family=' not in l:continue
  v=dict(re.findall(r'(\w+)=(\w+)',l.split('LR320 ',1)[1]))
  size,span=int(v['disk']),int(v['remoteSpan'])
  assert v['exact']=='true' and ((v['active']=='true')==(f.stem=='candidate' and size<max(1,span//4)))
  k=(v['family'],size,span,v['active'])
  rows[k].append(tuple(int(v[j]) for j in keys))
  counts[(v['family'],size)].add(span)
 assert len(rows)==8 and all(len(r)==2 for r in rows.values())
 for k,rs in sorted(rows.items()):
  print(f.parent.name,f.stem,*k,*(int(statistics.median(c)) for c in zip(*rs)),sep='\t')
assert len(counts)==8 and all(len(j)==1 for j in counts.values())
