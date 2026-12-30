import pathlib,sys,json,struct,duckdb,collections,random
p=pathlib.Path('studies/4772/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);resolve=g['resolve'];sha=g['sha'];MASK=g['MASK'];p=pathlib.Path('studies/4774/reference.py').read_text();h={};exec(p[:p.index('\nroot=')],h);catalog=h['catalog']
def decodekey(b):
 assert len(b)==8;x=int.from_bytes(b,'big')^(1<<63);return x-(1<<64) if x>>63 else x
def encodekey(x):return ((x^(1<<63))&((1<<64)-1)).to_bytes(8,'big')
def children(p,kind):
 if kind in (3,4):
  cap=4 if kind==3 else 16;n=p[0];at=(1+cap+7)//8*8;a=[(p[1+j],struct.unpack_from('<Q',p,at+8*j)[0]) for j in range(n)];assert 0<n<=cap
 elif kind==5:
  n=p[0];a=[(j,struct.unpack_from('<Q',p,264+8*p[1+j])[0]) for j in range(256) if p[1+j]!=48];assert n==len(a) and 0<n<=48
 elif kind==6:
  n=struct.unpack_from('<H',p)[0];a=[(j,struct.unpack_from('<Q',p,8+8*j)[0]) for j in range(256) if struct.unpack_from('<Q',p,8+8*j)[0]>>56];assert n==len(a) and 0<n<=256
 else:raise ValueError(kind)
 assert len({a for a,b in a})==len(a) and all(b>>56 for a,b in a);return sorted(a)
def prefix_node(p):
 cap=len(p)-9;n=p[cap];assert 0<n<=cap;return p[:n],struct.unpack_from('<Q',p,cap+1)[0]
def nested(get,root,kinds,blocks,seen):
 stack=[(root,b'')];rows=[]
 while stack:
  ptr,prefix=stack.pop();kind=(ptr>>56)&127;gate=bool(ptr>>63);kinds[(kind,'nested',gate)]+=1
  if kind==7:
   row=ptr&MASK;assert encodekey(row).startswith(prefix);rows.append(row);continue
  raw=ptr&~(1<<63);assert raw not in seen;seen.add(raw);p,kind,gate,b,off=get(ptr);blocks.add(b)
  if kind==1:
   pref,child=prefix_node(p);assert len(prefix)+len(pref)<=8;stack.append((child,prefix+pref));continue
  if kind in (8,9,10):
   assert len(prefix)==7
   if kind==8 or kind==9:n=p[0];cap=7 if kind==8 else 15;assert 0<n<=cap;values=list(p[1:1+n])
   else:n=struct.unpack_from('<H',p)[0];values=[i for i in range(256) if p[8+i//8]>>(i%8)&1];assert n==len(values)
   assert values==sorted(set(values));rows.extend(decodekey(prefix+bytes([x])) for x in values);continue
  assert kind in (3,4,5,6) and len(prefix)<8
  for k,child in reversed(children(p,kind)):stack.append((child,prefix+bytes([k])))
 assert rows==sorted(set(rows)) and all(x>=0 for x in rows);return rows
def full(get,root):
 stack=[(root,b'')];rows=[];seen=set();kinds=collections.Counter();blocks=set()
 while stack:
  ptr,pre=stack.pop();kind=(ptr>>56)&127;gate=bool(ptr>>63)
  if gate:
   assert len(pre)==8,(kind,pre.hex());rows.extend((decodekey(pre),r) for r in nested(get,ptr,kinds,blocks,seen));continue
  kinds[(kind,'outer',False)]+=1
  if kind==7:assert len(pre)==8;rows.append((decodekey(pre),ptr&MASK));continue
  assert ptr not in seen;seen.add(ptr);p,kind,gate,b,off=get(ptr);blocks.add(b)
  if kind==1:pref,child=prefix_node(p);stack.append((child,pre+pref));continue
  for k,child in reversed(children(p,kind)):stack.append((child,pre+bytes([k])))
 assert rows==sorted(rows);return rows,kinds,blocks
def point(get,root,key):
 k=encodekey(key);ptr=root;depth=0;seen=set();blocks=set();kinds=collections.Counter()
 while ptr:
  kind=(ptr>>56)&127;gate=bool(ptr>>63)
  if gate:assert depth==8;return nested(get,ptr,kinds,blocks,seen),len(blocks)
  if kind==7:assert depth==8;return [ptr&MASK],len(blocks)
  assert ptr not in seen;seen.add(ptr);p,kind,gate,b,off=get(ptr);blocks.add(b)
  if kind==1:
   pref,ch=prefix_node(p);assert depth+len(pref)<=8
   if k[depth:depth+len(pref)]!=pref:return [],len(blocks)
   depth+=len(pref);ptr=ch;continue
  assert depth<8;ptr=next((ch for byte,ch in children(p,kind) if byte==k[depth]),0);depth+=1
 return [],len(blocks)
root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4786/out/source.json')):
 z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];t=catalog(z)[0];idx=t['indexes'][0];maps,get=resolve(z,65536,idx);rows,kinds,blocks=full(get,idx['root']);c=duckdb.connect(str(root/a['file']),read_only=True);ext=c.execute('select k,rowid from t order by k,rowid').fetchall();c.close();assert rows==ext,(len(rows),len(ext),next((i for i,(x,y) in enumerate(zip(rows,ext)) if x!=y),None));ref=collections.defaultdict(list)
 for k,v in ext:ref[k].append(v)
 qs=[]
 for k in sorted(set(ref)|set(range(-10,160))):
  vals,nb=point(get,idx['root'],k);assert vals==ref.get(k,[]);qs.append(dict(key=k,rows=vals,blocks=nb))
 out.append(dict(profile=a['profile'],sourceSHA=a['sourceSHA'],file=a['file'],index=idx['name'],root=idx['root'],entries=len(rows),rowsSHA=sha(b''.join(struct.pack('<qQ',k,v) for k,v in rows)),kinds=[dict(kind=k,scope=s,gate=b,count=n) for (k,s,b),n in sorted(kinds.items())],physicalBlocks=sorted(blocks),queries=qs,allocatorBuffers=sum(len(x[2]) for x in maps),allocatedSlots=sum(len(y[1]) for x in maps for y in x[2].values())))
print(json.dumps(out,separators=(',',':')))
