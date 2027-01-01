import pathlib,re,json,statistics,collections
root=pathlib.Path(__file__).resolve().parent
rx=re.compile(r'source=(\S+) mode=(\S+) codec=(\S+) file=(\S+) rows=(\d+) bytes=(\d+) wire_sha=(\w+) total_alloc=(\d+) wall_ms=([\d.]+) exact=true')
rows=[]
for l in (root/'out/native-reference.txt').read_text().splitlines():
 m=rx.search(l)
 if m:
  s,mode,c,f,r,n,h,a,w=m.groups();rows.append(dict(source=s,mode=mode,codec=c,file=f,rows=int(r),bytes=int(n),wire_sha=h,alloc=int(a),wall=float(w)))
assert len(rows)==96
external={x['file']:x for x in (json.loads(l) for l in (root/'out/external.jsonl').read_text().splitlines())}
assert len(external)==96 and all(x['wire_sha']==external[x['file']]['wire_sha'] and x['rows']==external[x['file']]['rows'] and x['bytes']==external[x['file']]['bytes'] for x in rows)
for family in ('owid','go'):
 for mode in ('scatter','sparse','tiny'):
  a=[x for x in rows if x['source'].startswith(family+'-') and x['mode']==mode]
  stock={x['source']:x for x in a if x['codec']=='none'}
  for c in ('none','snappy','gzip','zstd'):
   b=[x for x in a if x['codec']==c]
   assert len(b)==4
   out=dict(family=family,mode=mode,codec=c,rows=b[0]['rows'],source_codec_arms=len(b), distinct_logical_sources=1,wire_bytes_min=min(x['bytes'] for x in b),wire_bytes_max=max(x['bytes'] for x in b),median_wire_ratio=round(statistics.median(x['bytes']/stock[x['source']]['bytes'] for x in b),4),median_alloc_ratio=round(statistics.median(x['alloc']/stock[x['source']]['alloc'] for x in b),4),median_wall_ratio=round(statistics.median(x['wall']/stock[x['source']]['wall'] for x in b),4))
   print(json.dumps(out,sort_keys=True))
