import pathlib,sys,json,struct,hashlib,zlib,zstandard
source=pathlib.Path('studies/3011/var-nullable-map.py').read_text();exec(source.split('def parse(root,oracle,capacity):')[0])
r=json.load(open('studies/3047/out/result.json'));root=pathlib.Path(r['root']);p=root/'__fragments'/r['fragment'];b=(p/'__fragment_metadata.tdb').read_bytes();foot=u64(b,len(b)-8);pos=len(b)-8-foot;ver,sz=struct.unpack_from('<IQ',b,pos);pos+=12;schema=b[pos:pos+sz].decode();pos+=sz+2+8;nt,last,ts,deleted=struct.unpack_from('<QQBB',b,pos);pos+=18+5*24+8;tabs=[struct.unpack_from('<5Q',b,pos+i*40) for i in range(8)];assert nt==3 and last==1
out=[]
for i,field in enumerate(r['fields']):
 col=(p/f'a{i}_var.tdb').read_bytes();offset=(p/f'a{i}.tdb').read_bytes();offs=vec(b,tabs[0][i],nt);vst=vec(b,tabs[1][i],nt);lens=vec(b,tabs[2][i],nt);rows=[]
 for j,q in enumerate(field['rows']):
  a,z=q['byte_range'];assert a==vst[j];kind={'raw':'none','zstd':'zstd','gzip':'gzip'}[field['name']];data,end=tile(col,a,kind);assert end==z and len(data)==lens[j] and sha(data)==q['decoded_sha'];a=offs[j];z=offs[j+1] if j+1<nt else len(offset);od,e=tile(offset,a,'zstd');assert e==z;cells=last if j+1==nt else 512;assert len(od)==cells*8;actual=list(struct.unpack('<'+'Q'*cells,od))+[len(data)];labels=[data[x:y] for x,y in zip(actual,actual[1:])];expected=[b'' if k<512 or k==1024 or k%4==0 else ('value-%04d'%k).encode() for k in range(j*512,j*512+cells)];assert labels==expected;rows.append(dict(tile=j,cells=cells,variable=dict(byte_range=q['byte_range'],decoded_bytes=len(data),decoded_sha=sha(data)),offsets=dict(byte_range=[a,z],decoded_bytes=len(od),decoded_sha=sha(od))))
 out.append(dict(root=str(root),fragment=r['fragment'],schema=schema,field=field['name'],rows=rows))
print(json.dumps(out,indent=2))
