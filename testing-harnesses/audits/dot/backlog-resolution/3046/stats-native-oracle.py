import pathlib,sys,struct,json,hashlib
base=pathlib.Path(sys.argv[1]);out=[]
source=json.load(open('studies/3041/out/result.json'));extra=json.load(open('studies/3043/out/result.json'))
def add(root,fragment,schema,field,kind,nullable,variable,rows):out.append(dict(root=str(root),fragment=fragment,schema=schema,field=field,type=kind,nullable=nullable,variable=variable,rows=rows))
def hexv(fmt,v):return struct.pack('<'+fmt,v).hex()
def source_schema(root,fragment):
 b=(root/'__fragments'/fragment/'__fragment_metadata.tdb').read_bytes();foot=struct.unpack_from('<Q',b,len(b)-8)[0];pos=len(b)-8-foot;v,n=struct.unpack_from('<IQ',b,pos);assert v==22;return b[pos+12:pos+12+n].decode()
for r in source:
 root=pathlib.Path(r['root']);capacity=10000 if str(root).endswith('3009') else 512;total=1300
 add(root,r['fragment'],r['schema'],'v',7,True,False,[dict(cells=min(capacity,total-i*capacity),nulls=x['nulls'],bounds=True,min=hexv('h',x['min']),max=hexv('h',x['max']),sum=hexv('q',x['sum'])) for i,x in enumerate(r['tiles'])])
 add(root,r['fragment'],r['schema'],'label',11,False,True,[dict(cells=min(capacity,total-i*capacity),nulls=0,bounds=True,min=x['label_min'].encode().hex(),max=x['label_max'].encode().hex(),sum='') for i,x in enumerate(r['tiles'])])
r=extra[0];root=base/'zs-tiledb-stats3042';schema=source_schema(root,r['fragment']);cells=[512,512,1]
add(root,r['fragment'],schema,'v',7,True,False,[dict(cells=cells[i],nulls=x['nulls'],bounds=x['valid_minmax'],min=hexv('h',x['fixed_min_raw']),max=hexv('h',x['fixed_max_raw']),sum=hexv('q',x['fixed_sum'])) for i,x in enumerate(r['rows'])])
add(root,r['fragment'],schema,'label',11,False,True,[dict(cells=cells[i],nulls=0,bounds=True,min=x['label_min'].encode().hex(),max=x['label_max'].encode().hex(),sum='') for i,x in enumerate(r['rows'])])
add(root,r['fragment'],schema,'float',3,False,False,[dict(cells=cells[i],nulls=0,bounds=True,min=x['float_min_bits'],max=x['float_max_bits'],sum=x['float_sum_bits']) for i,x in enumerate(r['rows'])])
r=extra[1];root=base/'zs-tiledb-filter3037';schema=source_schema(root,r['fragment']);cells=[9000,3001]
for x in r['fields']:
 if x['field']=='int32':add(root,r['fragment'],schema,'raw32',0,False,False,[dict(cells=cells[i],nulls=0,bounds=True,min=hexv('i',v['min']),max=hexv('i',v['max']),sum=hexv('q',v['sum'])) for i,v in enumerate(x['rows'])])
 else:add(root,r['fragment'],schema,'raw64',3,False,False,[dict(cells=cells[i],nulls=0,bounds=True,min=hexv('d',v['min']),max=hexv('d',v['max']),sum=v['producer_bits']) for i,v in enumerate(x['rows'])])
print(json.dumps(out,indent=2))
