import pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1]); shared={}
keys=['proofGET','proofBytes','writes','evicts','limitUsed','warmGET','warmBytes','hits']
print('pin\tarm\tfamily\tdisk\tremoteSpan\t'+'\t'.join(keys))
for f in sorted(p.glob('pin-*/*.log')):
 assert f.read_text().splitlines()[-1]=='PASS',f
 rows={}
 for line in f.read_text().splitlines():
  if 'LR319 family=' not in line:continue
  v=dict(re.findall(r'(\w+)=(\w+)',line.split('LR319 ',1)[1]))
  assert v['exact']=='true' and (v['bypass']=='true')==(f.stem=='bypass')
  k=(v['family'],int(v['disk']))
  rows.setdefault(k,[]).append([int(v[c]) for c in keys])
  shared.setdefault(k,set()).add(int(v['remoteSpan']))
 assert len(rows)==8
 for (fam,sz),rr in sorted(rows.items()):
  assert len(rr)==2
  print(f.parent.name,f.stem,fam,sz,next(iter(shared[(fam,sz)])),*(int(statistics.median(c)) for c in zip(*rr)),sep='\t')
assert len(shared)==8 and all(len(v)==1 for v in shared.values())
