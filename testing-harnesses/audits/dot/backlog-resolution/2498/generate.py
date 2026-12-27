import pathlib,hashlib,json,struct,math,itertools
import blosc2,msgpack
p=pathlib.Path(__file__).parent; fixtures={x['name']:x for x in json.loads((p.parent/'2495/fixtures.json').read_text())}; extra=json.loads((p.parent/'2496/data/manifest.json').read_text());fixtures.update({x['file'].removesuffix('.b2nd'):dict(path=str(p.parent/'2496/data'/x['file']),sha=x['sha']) for x in extra});prior=json.loads((p.parent/'2497/results.json').read_text())['results']; result=[]
for a in prior:
 f=fixtures[a['name']];b=pathlib.Path(f['path']).read_bytes();assert hashlib.sha256(b).hexdigest()==f['sha'];h=struct.unpack_from('>I',b,11)[0];end=h+struct.unpack_from('>Q',b,39)[0];tr=struct.unpack_from('>I',b,len(b)-22)[0];idx=blosc2.decompress2(b[end:len(b)-tr]);offs=struct.unpack('<'+'Q'*(len(idx)//8),idx);md=msgpack.unpackb(b[:h],raw=False,strict_map_key=False);_,_,shape,chunks,blocks,_,dtype=msgpack.unpackb(md[-1][2][0],raw=False);grid=tuple(math.ceil(s/c) for s,c in zip(shape,chunks)); assert len(offs)==math.prod(grid)
 def span(off):
  o=h+off;n=struct.unpack_from('<I',b,o+12)[0];assert n>=16 and o+n<=end;return [o,o+n]
 physical=sorted({tuple(span(o)) for o in offs if o<2**63}); each=[0,h,*[v[1] for v in physical],len(b)];assert each==sorted(each) and [v[0] for v in physical]==each[1:1+len(physical)]
 if physical: assert physical[-1][1]==end
 qlist=[]
 for q in a['queries']:
  ranges=set();ids=itertools.product(*(range(lo//c,(hi-1)//c+1) for (lo,hi),c in zip(q['slices'],chunks)))
  for v in ids:
   k=0
   for j,g in zip(v,grid):k=k*g+j
   off=offs[k]
   if off>>63:assert off==0x8100000000000000
   else:ranges.add(tuple(span(off)))
  assert sum(hi-lo for lo,hi in ranges)==q['data_read']; ranges=sorted(ranges|{(0,h),(end,len(b)-tr),(len(b)-23,len(b))}); qlist.append(dict(kind=q['kind'],data=q['data_read'],ranges=ranges,sha=q['sha']))
 result.append(dict(name=a['name'],path=f['path'],sha=f['sha'],cuts=each[1:],queries=qlist))
(p/'queries.json').write_text(json.dumps(result,separators=(',',':'))+'\n');print(len(result),sum(len(r['queries']) for r in result),'exact external query geometry pinned')
