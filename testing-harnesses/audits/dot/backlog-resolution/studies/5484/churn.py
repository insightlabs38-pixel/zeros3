import tarfile,pathlib,hashlib,collections,json,statistics
p=pathlib.Path('/tmp/zs-caida5484/as-caida.tar.gz');root=pathlib.Path(__file__).resolve().parent
assert hashlib.sha256(p.read_bytes()).hexdigest()=='6e06d0f4345d9e7f30bbe44bad9f67424abb956f8324bc2ce99c76a852f6c116'
def vl(x):return max(1,(x.bit_length()+6)//7)
def pages(edges):
 # Reference sorted edge grouping approximate native list+gap payload, no key/property text (separately charge 8B per edge ID in real native study).
 by=collections.defaultdict(list)
 for a,b,l in edges:by[a,l].append(b)
 table={};sizes=[];page=0;size=0
 for (a,l),bs in sorted(by.items()):
  prev=0
  for i,b in enumerate(sorted(bs)):
   n=vl(2*abs(b-a)+1) if i==0 else vl(b-prev)
   n+=8 # approximate stable key coordinate, not native packed compression
   if i==0:n+=vl(a)+4
   if size+n>8192 and size:
    sizes.append(size);page+=1;size=0
   table[a,b,l]=page;size+=n;prev=b
 if size:sizes.append(size)
 return table,sizes
def snapshots():
 with tarfile.open(p,'r:gz') as z:
  # tar member order is reverse chronological; iterate in archive order and
  # invert pair orientation, avoiding repeated seeks and huge retained sets.
  for ent in z:
   if not ent.isfile() or not ent.name.endswith('.txt'):continue
   raw=z.extractfile(ent).read();edges=set()
   for l in raw.splitlines():
    if l.startswith(b'#') or not l.strip():continue
    a,c,relation=map(int,l.split());assert relation in (-1,0,1,2);edges.add((a,c,relation))
   yield ent.name,hashlib.sha256(raw).hexdigest(),edges
rows=[];it=iter(snapshots());new,nh,b=next(it)
for name,h,a in it:
 add=b-a;gone=a-b;delta=add|gone
 r={'base':name,'next':new,'base_sha':h,'next_sha':nh,'base_edges':len(a),'next_edges':len(b),'added':len(add),'removed':len(gone),'churn':len(delta)/len(a)}
 for direction in (0,1):
  e={(x[direction],x[1-direction],x[2])for x in a};d={(x[direction],x[1-direction],x[2])for x in delta}
  tab,sizes=pages(e)
  # Existing deletion touched pages and insertion's nearest key predecessor proxy.
  verts=collections.defaultdict(set)
  for (v,w,l),pg in tab.items():verts[v].add(pg)
  touched_vertices={x[0]for x in d};touched=set()
  for v,s in verts.items():
   if v in touched_vertices:touched.update(s)
  exact_gone={tab[x[direction],x[1-direction],x[2]] for x in gone}
  r['dir'+str(direction)]={'base_pages':len(sizes),'touched_vertex_pages':len(touched),'touched_vertex_fraction':len(touched)/len(sizes),'deletion_pages':len(exact_gone),'deletion_fraction':len(exact_gone)/len(sizes),'touched_vertices':len(touched_vertices),'base_vertices':len(verts)}
 rows.append(r)
 new,nh,b=name,h,a
 print(name,r["next"],len(a),len(delta),round(r['churn'],4),round(r['dir0']['touched_vertex_fraction'],4),round(r['dir1']['touched_vertex_fraction'],4),flush=True)
assert len(rows)==121
rows.sort(key=lambda r:r["base"])
# Prospective split: first/last chronological quarter windows, select adjacent
# six transitions around max mismatch to avoid original fixed percentage assumption.
windows=[]
for quarter,part in [('early',rows[:30]),('late',rows[-30:])]:
 i=max(range(len(part)),key=lambda i:abs((part[i]['dir0']['touched_vertex_fraction']+part[i]['dir1']['touched_vertex_fraction'])/2-part[i]['churn']))
 start=max(0,min(i-2,len(part)-6));chosen=part[start:start+6]
 windows.append({'quarter':quarter,'snapshots':[{'name':chosen[0]['base'],'sha256':chosen[0]['base_sha']}]+[{'name':r['next'],'sha256':r['next_sha']}for r in chosen]})
(root/'out/churn.json').write_text(json.dumps({'source_sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'revisions':rows,'windows':windows},indent=2)+'\n')
(root/'out/windows.json').write_text(json.dumps(windows,indent=2)+'\n')
