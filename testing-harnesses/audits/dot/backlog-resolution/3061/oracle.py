import pathlib,struct,sys,json
base=pathlib.Path(sys.argv[1]);out=[]
source=pathlib.Path('studies/2973/schema-holdout-parse.py').read_text();exec(source.split('out=[]\nfor p in sorted(root.iterdir()):')[0].replace('root=pathlib.Path(sys.argv[1]);','root=pathlib.Path(".");'))
for name,receipt in [('zs-tiledb-filter3020','3021'),('zs-tiledb-filter3037','3038'),('zs-tiledb-delta3025','3025'),('zs-tiledb-delta3032','3032')]:
 root=base/name;f=next((root/'__fragments').glob('*/__fragment_metadata.tdb'));b=f.read_bytes();foot=struct.unpack_from('<Q',b,len(b)-8)[0];pos=len(b)-8-foot;ver,n=struct.unpack_from('<IQ',b,pos);assert ver==22;schema=b[pos+12:pos+12+n].decode();s=parse(decode((root/'__schema'/schema).read_bytes()));rows=json.load(open(f'studies/{receipt}/out/result.json'));fields=[]
 for i,(a,r) in enumerate(zip(s['attributes'],rows)):
  field=r.get('field');assert field==a['name'];cellWidth={7:2,0:4,3:8,1:8}[a['type']];tiles=[]
  for j,q in enumerate(r['tiles']):
   n=q.get('decoded_bytes',q.get('raw_bytes'));sha=q.get('decoded_sha',q.get('expected_sha',q.get('raw_sha')))
   if n is None:n=sum(c['original'] for c in q['chunks'])
   # 3038 field-level tiles use exact decoded_sha with subchunk sizes.
   tiles.append(dict(tile=j,byte_range=q['byte_range'],decoded_bytes=n,cells=n//cellWidth,sha=sha))
  fields.append(dict(name=field,file=f'a{i}.tdb',filters=a['filters']['filters'],tiles=tiles))
 out.append(dict(root=str(root),fragment=f.parent.name,schema=schema,fields=fields))
print(json.dumps(out,indent=2))
