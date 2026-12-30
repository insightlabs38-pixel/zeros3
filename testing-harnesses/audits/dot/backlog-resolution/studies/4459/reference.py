"""Independent legacy HDF5 v0 / v1 object header / v1 raw chunk B-tree directory."""
import pathlib,sys,hashlib,json,struct,collections
roots={4443:pathlib.Path(sys.argv[1]),4451:pathlib.Path(sys.argv[2]),4446:pathlib.Path(sys.argv[3])};sha=lambda b:hashlib.sha256(b).hexdigest()
def parse(b):
 u=lambda a,n:int.from_bytes(b[a:a+n],'little')
 def span(a,n):assert 0<=a<=len(b) and 0<=n<=len(b)-a;return b[a:a+n]
 assert span(0,8)==b'\x89HDF\r\n\x1a\n' and b[8]==0 and b[13]==8 and b[14]==8
 base=u(24,8);eof=u(40,8);assert base==0 and eof==len(b);root=u(64,8)
 def messages(a):
  assert span(a,1)==b'\x01';n=u(a+2,2);size=u(a+8,4);span(a+16,size);pos=a+16;end=pos+size;result={}
  for i in range(n):
   assert pos+8<=end;ty=u(pos,2);sz=u(pos+2,2);flags=u(pos+4,1);assert sz%8==0 and pos+8+sz<=end
   if ty:assert ty not in result;result[ty]=(span(pos+8,sz),flags)
   pos+=8+sz
  assert pos==end;return result
 rm=messages(root);sym=rm[17][0];gb=int.from_bytes(sym[:8],'little');heap=int.from_bytes(sym[8:16],'little');assert span(heap,8)==b'HEAP\0\0\0\0';hs=u(heap+8,8);hp=u(heap+24,8);h=span(hp,hs)
 def name(off):
  assert 0<=off<len(h);end=h.index(0,off);return h[off:end].decode()
 def node(a,typ,keysize,seen,wantlevel=None):
  assert a not in seen;seen.add(a);assert span(a,4)==b'TREE' and u(a+4,1)==typ;level=u(a+5,1);n=u(a+6,2);assert n>0 and (wantlevel is None or level==wantlevel)
  pos=a+24;span(pos,n*(keysize+8)+keysize);keys=[]
  for _ in range(n):keys.append((span(pos,keysize),u(pos+keysize,8)));pos+=keysize+8
  if level:
   out=[]
   for _,child in keys:out.extend(node(child,typ,keysize,seen,level-1))
   return out
  return keys
 group_nodes=set();g=[]
 for _,sn in node(gb,0,8,group_nodes):
  assert span(sn,5)==b'SNOD\x01';n=u(sn+6,2);span(sn+8,n*40)
  for i in range(n):
   off=sn+8+40*i;g.append((name(u(off,8)),u(off+8,8)))
 assert len(g)==1 and g[0][0] in ('weather','dset_szip');dsname,ds=g[0];dm=messages(ds);d=dm[1][0];assert d[0]==1;rank=d[1];assert 1<=rank<=8
 shape=[int.from_bytes(d[8+8*i:16+8*i],'little') for i in range(rank)];layout=dm[8][0];assert layout[0]==3 and layout[1]==2 and layout[2]==rank+1
 ib=int.from_bytes(layout[3:11],'little');dims=[int.from_bytes(layout[11+4*i:15+4*i],'little') for i in range(rank+1)];assert all(x>0 for x in dims);chunksize=dims[:-1];dtype=dm[3][0];assert int.from_bytes(dtype[4:8],'little')==dims[-1]
 filters=dm[11][0];assert filters[0]==1 and filters[1]==1;fid,nlen,ff,nv=struct.unpack_from('<HHHH',filters,8);assert fid==4 and nlen%8==0;fp=16+nlen;params=list(struct.unpack_from('<'+'I'*nv,filters,fp));assert nv==4
 tree_nodes=set();entries=[];coords=set();ranges=[]
 for k,off in node(ib,1,8+8*(rank+1),tree_nodes):
  sz,mask=struct.unpack_from('<II',k);xy=list(struct.unpack_from('<'+'Q'*(rank+1),k,8));assert xy[-1]==0 and all(0<=xy[i]<shape[i] and xy[i]%chunksize[i]==0 for i in range(rank));assert mask in (0,1) and sz>0 and tuple(xy) not in coords;coords.add(tuple(xy));wire=span(off,sz);ranges.append((off,off+sz))
  entries.append(dict(row=xy[0],col=xy[1],offset=off,wireBytes=sz,wireSHA=sha(wire),mask=mask))
 ranges.sort();assert all(a[1]<=b[0] for a,b in zip(ranges,ranges[1:]));entries.sort(key=lambda q:(q['row'],q['col']))
 return dict(name=dsname,objectHeader=ds,rootGroup=root,chunkTree=ib,treeNodes=len(tree_nodes),groupNodes=len(group_nodes),shape=shape,chunk=chunksize,bits=dims[-1]*8,params=params,chunks=entries)
rows=[]
for n,root in roots.items():
 for q in json.load(open(f'studies/{n}/out/result.json'))['rows']:
  b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];r=parse(b)
  for k in ('shape','chunk','bits','params'):assert r[k]==q[k],(q['file'],k,r[k],q[k])
  assert r['chunks']==[{k:x[k] for k in ('row','col','offset','wireBytes','wireSHA','mask')} for x in q['chunks']],q['file']
  rows.append(dict(file=q['file'],sourceStudy=n,fileSHA=q['fileSHA'],**r));print(q['file'],r['treeNodes'],file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),treeNodes=sum(r['treeNodes'] for r in rows),maxNodes=max(r['treeNodes'] for r in rows)),separators=(',',':')))
