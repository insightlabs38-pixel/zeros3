import pathlib,sys,struct,json,zlib,zstandard,numpy as np,math,hashlib
source=pathlib.Path('studies/3011/var-nullable-map.py').read_text();exec(source.split('def parse(root,oracle,capacity):')[0]);base=pathlib.Path(sys.argv[1]);cases=[('zs-tiledb-varnull3010',5),('zs-tiledb-stats3042',5),('zs-tiledb-filter3037',10),('zs-tiledb-deletecon3003',7)];out=[]
for name,fields in cases:
 p=next((base/name/'__fragments').glob('*/__fragment_metadata.tdb'));b=p.read_bytes();agg,conditions=struct.unpack_from('<QQ',b,len(b)-24);raw,end=tile(b,agg,'gzip',True);pos=0;rows=[]
 for i in range(fields):
  mn=u64(raw,pos);pos+=8;mi=raw[pos:pos+mn];pos+=mn;mx=u64(raw,pos);pos+=8;ma=raw[pos:pos+mx];pos+=mx;s=raw[pos:pos+8];pos+=8;n=u64(raw,pos);pos+=8;assert len(mi)==mn and len(ma)==mx and len(s)==8;rows.append(dict(field=i,min=mi.hex(),max=ma.hex(),sum=s.hex(),nulls=n))
 assert pos==len(raw);pr,_=tile(b,conditions,'gzip',True);cnt=u64(pr,0);pos=8;cond=[]
 for i in range(cnt):
  n=u64(pr,pos);pos+=8;cond.append(pr[pos:pos+n].decode());pos+=n
 assert pos==len(pr);out.append(dict(root=name,fragment=p.parent.name,aggregate_wire=end-agg,fields=rows,conditions=cond))
# Independent known aggregate controls: full nullable producer rows, exact physical min/max/aggregate count.
r=out[0]['fields'];assert (struct.unpack('<h',bytes.fromhex(r[0]['min']))[0],struct.unpack('<h',bytes.fromhex(r[0]['max']))[0],struct.unpack('<q',bytes.fromhex(r[0]['sum']))[0],r[0]['nulls'])==(24830,30850,29900611,260);assert r[1]['min']=='' and bytes.fromhex(r[1]['max'])==b'x089-y000-29410'
r=out[1]['fields'];assert (struct.unpack('<h',bytes.fromhex(r[0]['min']))[0],struct.unpack('<h',bytes.fromhex(r[0]['max']))[0],struct.unpack('<q',bytes.fromhex(r[0]['sum']))[0],r[0]['nulls'])==(27200,30850,12905122,586);assert r[1]['min']=='' and bytes.fromhex(r[1]['max'])==b'l1024';assert all(math.isnan(struct.unpack('<d',bytes.fromhex(r[2][k]))[0]) for k in ('min','max','sum'))
r=out[2]['fields'];q=json.load(open('studies/3043/out/result.json'))[1]['fields'];a=q[0]['rows'];assert (struct.unpack('<i',bytes.fromhex(r[0]['min']))[0],struct.unpack('<i',bytes.fromhex(r[0]['max']))[0],struct.unpack('<q',bytes.fromhex(r[0]['sum']))[0])==(min(x['min'] for x in a),max(x['max'] for x in a),sum(x['sum'] for x in a));f=q[1]['rows'];assert struct.unpack('<d',bytes.fromhex(r[3]['min']))[0]==min(x['min'] for x in f) and struct.unpack('<d',bytes.fromhex(r[3]['max']))[0]==max(x['max'] for x in f);out[2]['float_agg_sum']=dict(producer=struct.unpack('<d',bytes.fromhex(r[3]['sum']))[0],sum_tiles=sum(x['producer_sum'] for x in f),math_fsum_tile_references=math.fsum(x['fsum'] for x in f))
print(json.dumps(out,indent=2))
