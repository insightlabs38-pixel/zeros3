import pathlib,json,hashlib,struct,math
import blosc2
p=pathlib.Path(__file__).parent
# Use the exact previously verified external range reader, not a duplicate decoder.
scope={'__file__':str(p.parent/'2502/experiment.py')};src=(p.parent/'2502/experiment.py').read_text();exec(src[:src.index('results=[]')],scope);Reader=scope['Reader'];fixtures=scope['fixtures'];prior=scope['prior'];sha=scope['sha'];rows=[]
for a in prior:
 if a['name'] not in ('map-old','point-old','lz4-old'):continue
 f=fixtures[a['name']];path=pathlib.Path(f['path']);raw=path.read_bytes();assert sha(raw)==f['sha'];r=Reader(path);h=r.h;end=r.end;group={0,h,end,len(raw)};block=set(group)
 for off in sorted(set(r.off)):
  if off>>63:continue
  start=h+off;head=raw[start:start+32];n,bs,c=struct.unpack_from('<III',head,4);assert start+c<=end;group.update((start,start+c));block.update((start,start+c));sp=head[31]>>4&7
  if not sp and not head[2]&2:
   nt=(n+bs-1)//bs;offs=struct.unpack_from('<'+'I'*nt,raw,start+32);block.update(start+o for o in offs)
  elif head[2]&2:
   block.update(start+32+o for o in range(0,n,bs))
 meta=[(0,h),(end,len(raw)-struct.unpack_from('>I',raw,len(raw)-22)[0]),(len(raw)-23,len(raw))]
 original=r.read;queries=[]
 for q in a['queries']:
  reads=[]
  def tracked(o,n): reads.append((o,o+n));return original(o,n)
  r.read=tracked;v,m=r.query(q['slices']);assert sha(v.tobytes())==q['sha'];ranges=[]
  for lo,hi in sorted(reads+meta):
   if ranges and lo<=ranges[-1][1]: ranges[-1][1]=max(ranges[-1][1],hi)
   else:ranges.append([lo,hi])
  queries.append(dict(kind=q['kind'],ranges=ranges,block_requested=m['physical_bytes'],sha=q['sha']))
 r.f.close();rows.append(dict(name=a['name'],path=f['path'],sha=f['sha'],components=sorted(group-{0}),blocks=sorted(block-{0}),queries=queries)); print(a['name'],'physical components',len(group)-1,'block cuts',len(block)-1,'actual queries',len(queries))
(p/'queries.json').write_text(json.dumps(rows,separators=(',',':'))+'\n')
