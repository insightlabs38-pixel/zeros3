import pathlib,json,hashlib,numpy as np,zarr
p=pathlib.Path(__file__).parent;src=p.parent/'2105/v3';fix=json.loads((p.parent/'2105/fixture.json').read_text());stock=json.loads((p/'external-results.json').read_text());rows=[]
for r in sorted((p.parent/'2105').glob('native-*')):
 root=r/'restored'
 if not root.is_dir() or not (r/'frames.json').is_file():continue
 g=zarr.open_group(str(root),mode='r',zarr_format=3)
 for name,q in fix['arrays'].items():
  a=g[name];assert hashlib.sha256(np.ascontiguousarray(a[...]).tobytes()).hexdigest()==q['updated_sha256']
  old={str(x.relative_to(src/name)):x.read_bytes() for x in (src/name).rglob('*') if x.is_file()}
  cur={str(x.relative_to(root/name)):x.read_bytes() for x in (root/name).rglob('*') if x.is_file()}
  assert old['zarr.json']==cur['zarr.json']
  change=[x for x in set(old)|set(cur) if old.get(x)!=cur.get(x)];n=sum(len(cur[x]) for x in change if x in cur)
  assert set(change)==set(stock[name]['changed_paths'])
  row={'run':r.name,'name':name,'stock_changed_bytes':stock[name]['changed_bytes'],'native_changed_bytes':n,'ratio':n/stock[name]['changed_bytes'],'native_total':sum(map(len,cur.values())),'stock_total':stock[name]['new_bytes'],'changed_count':len(change)}
  rows.append(row);print(r.name,name,row['stock_changed_bytes'],n,row['ratio'])
assert rows
(p/'comparison.json').write_text(json.dumps(rows,indent=2)+'\n')
