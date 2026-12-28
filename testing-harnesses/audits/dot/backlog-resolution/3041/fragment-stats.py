import pathlib,struct,sys,json,zlib,zstandard,numpy as np,math,hashlib
source=pathlib.Path('studies/3011/var-nullable-map.py').read_text();exec(source.split('def parse(root,oracle,capacity):')[0])
base=pathlib.Path(sys.argv[1]);out=[]
for r in json.load(open('studies/3011/out/result.json')):
 p=pathlib.Path(r['root'])/'__fragments'/r['fragment'];b=(p/'__fragment_metadata.tdb').read_bytes();footer=u64(b,len(b)-8);pos=len(b)-8-footer;ver,sz=struct.unpack_from('<IQ',b,pos);pos+=12+sz+2;ln,split=struct.unpack_from('<QQ',b,pos);pos+=16+ln+8;nt,last,ts,dl=struct.unpack_from('<QQBB',b,pos);pos+=18+5*24+8;tabs=[struct.unpack_from('<5Q',b,pos+i*40) for i in range(8)];assert nt==len(r['tiles']);rawstats={}
 for t in range(4,8):
  for k in range(5):rawstats[t,k],_=tile(b,tabs[t][k],'gzip',True)
 def fixedstat(t,k,width,fmt):
  v=rawstats[t,k];a,z=struct.unpack_from('<QQ',v);assert z==0 and a==nt*width and len(v)==16+a;return struct.unpack_from('<'+fmt*nt,v,16)
 def varstat(t,k):
  v=rawstats[t,k];a,z=struct.unpack_from('<QQ',v);assert a==nt*8 and len(v)==16+a+z;off=list(struct.unpack_from('<'+'Q'*nt,v,16))+[z];assert off[0]==0 and off==sorted(off);data=v[16+a:];return [data[x:y] for x,y in zip(off,off[1:])]
 def sums(t,k,fmt):
  v=rawstats[t,k];n=u64(v,0);assert len(v)==8+8*n;return struct.unpack_from('<'+fmt*n,v,8)
 mins,maxs=fixedstat(4,0,2,'h'),fixedstat(5,0,2,'h');vmin,vmax=varstat(4,1),varstat(5,1);summed,nulls=sums(6,0,'q'),sums(7,0,'Q');rows=sums(6,4,'q');assert sums(6,1,'q')==sums(7,1,'Q')==() and sums(7,4,'Q')==();observed=[]
 for i,t in enumerate(r['tiles']):
  values={}
  for name,kind in [('a0','none'),('a0_validity','rle'),('a1','zstd'),('a1_var','none'),('d1','zstd')]:
   p0=(p/(name+'.tdb')).read_bytes();a,z=t['columns'][name]['byte_range'];v,end=tile(p0,a,kind);assert end==z and sha(v)==t['columns'][name]['decoded_sha'];values[name]=v
  vals=np.frombuffer(values['a0'],dtype='<i2');mask=np.frombuffer(values['a0_validity'],dtype='u1').astype(bool);vv=vals[mask];off=list(struct.unpack('<'+'Q'*t['cells'],values['a1']))+[len(values['a1_var'])];labels=[values['a1_var'][a:z] for a,z in zip(off,off[1:])];coords=np.frombuffer(values['d1'],dtype='<i4');assert (int(vv.min()),int(vv.max()),int(vv.sum()),int((~mask).sum()),min(labels),max(labels),int(coords.sum()))==(mins[i],maxs[i],summed[i],nulls[i],vmin[i],vmax[i],rows[i]);observed.append(dict(tile=i,min=mins[i],max=maxs[i],sum=summed[i],nulls=nulls[i],label_min=vmin[i].decode(),label_max=vmax[i].decode(),row_sum=rows[i]))
 out.append(dict(root=r['root'],fragment=r['fragment'],schema=r['schema'],tiles=observed,stats_bytes=sum(map(len,rawstats.values()))))
print(json.dumps(out,indent=2))
