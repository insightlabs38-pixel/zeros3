"""Original PostgreSQL B-tree v4 physical key/heap-TID/posting-list receipt."""
import pathlib,sys,json,struct,csv,re,collections,hashlib
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];sha=g['sha']
def tid(p,at=0):
 hi,lo,n=struct.unpack_from('<HHH',p,at);return ((hi<<16)|lo,n)
def texttid(v):return f'({v[0]},{v[1]})'
def readindex(z,w,stats,itemOracle):
 pages={};tuples=[];physical=[];postings=0
 for block in range(len(z)//8192):
  p=z[block*8192:(block+1)*8192];h=header(p,block);assert h and h['special']==8176;prev,nxt,level,flags,cycle=struct.unpack_from('<IIIHH',p,8176);pages[block]=dict(prev=prev,next=nxt,level=level,flags=flags,cycle=cycle);r=pages[block]
  if block==0:
   magic,version,root,lev,fast,fastlev=struct.unpack_from('<6I',p,24);assert magic==0x053162 and version==4 and flags&8;meta=dict(root=root,level=lev,fastroot=fast,fastlevel=fastlev);continue
  q=stats[block];assert (prev,nxt,level,flags)==tuple(int(q[k]) for k in ('btpo_prev','btpo_next','btpo_level','btpo_flags'));ls=items(p,h);r['items']=len(ls);out=[]
  for x in ls:
   assert x['lp_len']>0;v=p[x['lp_off']:x['lp_off']+x['lp_len']];b,o=tid(v);info=struct.unpack_from('<H',v,6)[0];assert info&8191==len(v) and not info&0xc000;alt=bool(info&0x2000);posting=alt and bool(o&0x2000);pivot=alt and not posting;hk=bool(nxt and x['lp']==1);q=itemOracle[(block,x['lp'])];assert q['ctid']==texttid((b,o)) and int(q['itemlen'])==len(v);assert q['nulls']=='f' and q['vars']=='f';key=None;vs=[];htid=None
   if pivot:
    nattrs=o&0xfff;assert nattrs in (0,1);key=int.from_bytes(v[8:8+w],'little',signed=True) if nattrs else None
    if o&0x1000:htid=tid(v,len(v)-6)
   elif posting:
    n=o&0xfff;assert n>1 and b%8==0 and b>=8+w and b+n*6<=len(v);key=int.from_bytes(v[8:8+w],'little',signed=True);vs=[tid(v,b+6*i) for i in range(n)];assert vs==sorted(set(vs));htid=vs[0];postings+=1
   else:
    key=int.from_bytes(v[8:8+w],'little',signed=True);vs=[(b,o)];htid=vs[0]
   assert (texttid(htid) if htid else '')==q['htid'];oracle=[(int(a),int(b)) for a,b in re.findall(r'\((\d+),(\d+)\)',q['tids'])];assert (vs if posting else [])==oracle
   row=dict(page=block,item=x['lp'],state=x['lp_flags'],ctid=[b,o],length=len(v),pivot=pivot,posting=posting,highkey=hk,key=key,heapTIDs=vs,heapTID=htid,rawSHA=sha(v));out.append(row);tuples.append(row)
   if flags&1 and not hk and not pivot:physical.extend((key,*t) for t in vs)
  r['tuples']=out
 assert meta['root'] in pages and pages[meta['root']]['flags']&2
 # follow original live leaf sibling chain from leftmost page, compare physical
 # key/TID order independent of on-disk allocation order.
 leaves=[b for b,p in pages.items() if p['flags']&1 and not p['flags']&0x14];left=[b for b in leaves if not pages[b]['prev']];assert len(left)==1;b=left[0];seen=set();ordered=[]
 while b:
  assert b in leaves and b not in seen;seen.add(b);p=pages[b]
  for q in p['tuples']:
   if not q['highkey'] and not q['pivot']:ordered.extend((q['key'],*t) for t in q['heapTIDs'])
  n=p['next'];assert not n or pages[n]['prev']==b;b=n
 assert seen==set(leaves) and ordered==sorted(ordered);assert sorted(physical)==ordered
 return meta,pages,tuples,ordered,postings
root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4792/out/source.json')):
 sd=root/a['stage'];r=[]
 for label,w in [('idx',8),('grp_idx',4)]:
  z=(sd/(label+'.bin')).read_bytes();stats={int(q['b']):q for q in csv.DictReader(open(sd/(label+'-stats.csv')))};itemOracle={(int(q['b']),int(q['itemoffset'])):q for q in csv.DictReader(open(sd/(label+'-items.csv')))};meta,pages,tuples,rows,postings=readindex(z,w,stats,itemOracle);qs=[];keys=sorted(set(v[0] for v in rows));bounds=[(None,None),(keys[0],keys[0]),(keys[-1],keys[-1]),(-1,-1),(keys[0],keys[min(3,len(keys)-1)]),(keys[len(keys)//2],keys[min(len(keys)-1,len(keys)//2+4)])];
  for lo,hi in bounds:
   selected=[v for v in rows if (lo is None or v[0]>=lo) and (hi is None or v[0]<=hi)];qs.append(dict(hasLower=lo is not None,hasUpper=hi is not None,lower=lo or 0,upper=hi or 0,count=len(selected),sha=sha(b''.join(struct.pack('<qIH',*v) for v in selected))))
  r.append(dict(name=label,sourceSHA=sha(z),bytes=len(z),meta=meta,pages=len(pages),tuples=len(tuples),postings=postings,physicalTIDs=len(rows),rowsSHA=sha(b''.join(struct.pack('<qIH',*v) for v in rows)),leafPages=sum(bool(p['flags']&1) for p in pages.values()),ranges=qs))
 out.append(dict(stage=a['stage'],indexes=r))
print(json.dumps(out,separators=(',',':')))
