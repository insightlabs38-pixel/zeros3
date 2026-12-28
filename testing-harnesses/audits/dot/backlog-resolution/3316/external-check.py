import pathlib,struct,hashlib,json,decimal,pyarrow as pa,pyarrow.parquet as pq
D=decimal.Decimal
s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('def project(')])
root=pathlib.Path('studies/3316');expected=[]
for i in range(6):expected.append(dict(vector_float=[i+.5,-0.0,2.0**-149,-.25,100.0],vector_double=[i+.25,-0.0,2.0**-1074],vector_flba=[-0.0,2.0**-24],vector_i64=[9,10],vector_i32=[i],vector_short=[-7],vector_unsigned_long=[2**64-1],vector_int_decimal=[D('1.25')],vector_flba_decimal=[D('317.44')],vector_decimal64=[D('1234567890123456.78')],vector_boolean=[True,False],vector_nested=None if i in (1,4) else {'vec':[7,8]},vector_nullable=None if i<2 else [7,8],vector_list=[[],[None],[[1,2]],[[3,4],[5,6]],[None,[7,8]],[[9,10],None,[11,12]]][i]))
fields=list(expected[0]);dims=[5,3,2,2,1,1,1,1,1,1,2,2,2,2]
# Independent expected physical leaf bytes and level pairs, from published data table.
def rawval(name,v):
 if name=='vector_float':return struct.pack('<f',v)
 if name=='vector_double':return struct.pack('<d',v)
 if name=='vector_flba':return struct.pack('<e',v)
 if name=='vector_i64':return struct.pack('<q',v)
 if name=='vector_unsigned_long':return struct.pack('<Q',v)
 if name=='vector_int_decimal':return struct.pack('<i',int(v*100))
 if name=='vector_flba_decimal':return int(v*100).to_bytes(4,'big',signed=True)
 if name=='vector_decimal64':return struct.pack('<q',int(v*100))
 if name=='vector_boolean':return bytes([int(v)])
 return struct.pack('<i',v)
def recs(values,name):
 levels=[];vals=[];md=3 if name=='vector_list' else 2 if name in ('vector_nested','vector_nullable') else 1;mr=2 if name=='vector_list' else 1
 for val0 in values:
  if name=='vector_nested':val0=None if val0 is None else val0['vec']
  if name=='vector_list':
   if not val0:levels.append(0);continue
   for j,vec in enumerate(val0):
    start=0 if j==0 else 1
    if vec is None:levels.append(start*(md+1)+1);continue
    for k,v in enumerate(vec):levels.append((start if k==0 else 2)*(md+1)+3);vals.append(rawval(name,v).hex())
  elif val0 is None:levels.append(0)
  else:
   for j,v in enumerate(val0):levels.append((0 if j==0 else 1)*(md+1)+md);vals.append(rawval(name,v).hex())
 return dict(name=name,dim=dims[fields.index(name)],maxdef=md,maxrep=mr,levels=levels,values=vals)
checks=[recs([r[k]for r in expected],k)for k in fields];(root/'expected.json').write_text(json.dumps(checks,separators=(',',':'))+'\n')
receipts=[];pins={'finite_vector_v1.parquet':'32b921b33aa197e3a7e40e0850389964725fd0f706ce3aa6ef21cb4e2ee79f36','finite_vector_v2.parquet':'d681ff24121e1f2dec67fecfcfab9bf91938b1c0ec69fe10c00ec385be340e1e'}
def check(path,cols):
 b=path.read_bytes();n=struct.unpack_from('<I',b,len(b)-8)[0];off=len(b)-8-n;r=Reader(b,off);f=r.st();assert r.at==len(b)-8;annotations=[]
 for q in val(f,2)[1]:
  if 10 in q and 20 in val(q,10):
   ann=val(q,10);assert len(ann)==1 and val(q,6)==3;annotations.append((val(q,4).decode(),val(ann[20][1],1)));del q[10]
 footer=st(f);cp=b[:off]+footer+struct.pack('<I',len(footer))+b'PAR1';assert cp[:off]==b[:off];table=pq.ParquetFile(pa.BufferReader(cp)).read();assert table.num_rows==6 and table.column_names==cols
 for k in cols:assert recs(table[k].to_pylist(),k)==checks[fields.index(k)]
 return dict(file=path.name,sha=sha(b),bytes=len(b),unchanged_body=off,annotations=annotations,rows=table.num_rows,columns=len(cols))
for name,pin in pins.items():
 p=root/name;assert sha(p.read_bytes())==pin
 try:pq.ParquetFile(p);direct='supported'
 except Exception as e:direct=type(e).__name__+': '+str(e)
 q=check(p,fields);q['direct_read']=direct;assert [x[1]for x in q['annotations']]==dims;receipts.append(q)
if len(__import__('sys').argv)>1:
 dest=pathlib.Path(__import__('sys').argv[1]);p=dest/'v1-selected.parquet';receipts.append(check(p,['vector_float','vector_nullable','vector_list']));p=dest/'v2-selected.parquet';receipts.append(check(p,['vector_i32','vector_flba_decimal','vector_list']))
print(json.dumps(receipts,indent=2))
