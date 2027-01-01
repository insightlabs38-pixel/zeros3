import json,pathlib,collections,hashlib,datetime,struct
import duckdb
root=pathlib.Path(__file__).resolve().parents[2]/'fixtures/impala5076'
rows=[json.loads(l) for l in (pathlib.Path(__file__).parent/'out/reference.jsonl').open()]
con=duckdb.connect()
print('DuckDB',duckdb.__version__)
def duck_sem(v):
 t=v['t']
 if t=='variant-null':return None
 if t=='true':return True
 if t=='false':return False
 if t=='int':return int(v['v'])
 if t=='string':return v['v']
 if t=='array':return [duck_sem(x) for x in v['v']]
 if t=='object':return {k:duck_sem(x) for k,x in v['v'].items()}
 if t=='date-days':return datetime.date(1970,1,1)+datetime.timedelta(days=int(v['v']))
 if t=='timestamp-micros':return datetime.datetime(1970,1,1,tzinfo=datetime.timezone.utc)+datetime.timedelta(microseconds=int(v['v']))
 if t=='timestamp-ntz-micros':return datetime.datetime(1970,1,1)+datetime.timedelta(microseconds=int(v['v']))
 raise AssertionError(t)
for x in rows:
 p=root/x['path']
 if p.suffix!='.parquet':continue
 types={r[0]:r[1] for r in con.execute('describe select * from read_parquet(?,hive_partitioning=false)',[str(p)]).fetchall()}
 if types.get('v')=='VARIANT':
  expected={z['path'][1]:duck_sem(z['value']) for z in x['decoded']}
  actual={}
  for i,v,isnull in con.execute('select id,v,v is null from read_parquet(?,hive_partitioning=false)',[str(p)]).fetchall():
   if i in expected:
    actual[i]=v
    if v!=expected[i]:raise AssertionError((p,i,str(v)[:100],str(expected[i])[:100]))
   else:assert isnull
  assert set(actual)==set(expected)
  print(x['path'],'independent DuckDB logical VARIANT exact',len(actual))
  continue
 expected=collections.Counter((z['path'][1],z['metadata_sha'],z['value_sha']) for z in x['decoded'])
 actual=collections.Counter()
 def find(v,rid):
  if isinstance(v,dict) and set(v)=={'metadata','value'} and isinstance(v['metadata'],bytes) and isinstance(v['value'],bytes):
   actual[(rid,hashlib.sha256(v['metadata']).hexdigest(),hashlib.sha256(v['value']).hexdigest())]+=1
  elif isinstance(v,dict):
   for v2 in v.values():find(v2,rid)
  elif isinstance(v,(tuple,list)):
   for v2 in v:find(v2,rid)
 c=con.execute('select * from read_parquet(?, hive_partitioning=false)',[str(p)])
 names=[a[0] for a in c.description]
 for r in c.fetchall():
  row=dict(zip(names,r));find(row,row['id'])
 assert expected==actual,(p,len(expected),len(actual))
 print(x['path'],'independent physical pair multiset exact',sum(actual.values()))
def semantic(v):
 t=v['t']
 if t=='variant-null':return None
 if t=='true':return True
 if t=='false':return False
 if t=='int':return int(v['v'])
 if t=='string':return v['v']
 if t=='array':return [semantic(x) for x in v['v']]
 if t=='object':return {k:semantic(x) for k,x in v['v'].items()}
 return v
for x in rows:
 case=x['path'].split('/')[0]
 if case in ('iceberg_v3_variant_multipage','iceberg_v3_variant_one_row_pages'):
  for z in x['decoded']:
   assert semantic(z['value'])['pos']==z['path'][1]
  if case.endswith('one_row_pages'):
   byid={z['path'][1]:semantic(z['value']) for z in x['decoded']}
   assert set(byid)=={i for i in range(40) if i%7!=3}
   assert all(len(byid[i]['pad'])==60 for i in (1,21,39))
  print(case,'all nonnull Variant position values exact',len(x['decoded']))
 if case in ('iceberg_v3_variant_avro','iceberg_v3_variant_orc','iceberg_v3_variant_mixed'):
  assert [semantic(z['value']) for z in x['decoded']]==[42,'hello',{'age':30,'name':'Alice'},None] and x['rows']==5
  assert x['decoded'][-1]['value']['t']=='variant-null' and x['counts']['null_native_values']==1
  print(x['path'],'Java documented semantics exact; SQL vs variant null distinct')
 if case=='iceberg_v3_spark_variant':
  v={z['path'][1]:semantic(z['value']) for z in x['decoded']}
  known={1:{'a':1,'b':2},2:{'a':1,'b':2},3:{'a':1,'b':2,'c':3},4:{'a':{'x':2,'y':1},'b':0},5:{'a':1,'b':2,'c':3},6:{'a':1,'B':2},7:[{'a':1,'b':2},{'c':3,'d':4}],8:{'s':'hello','n':None,'i':123456789012,'b':True},9:{'a':1,'b':'x'*300},10:{'a':1,'b':'x'*70000},11:{f'f{i:03d}':i for i in range(300)},12:{'a':1,'b':2},13:{'a':1,'b':2},14:{},15:{'z':{'y':{'x':[{'w':1,'v':2}]}},'a':0},16:{'a':1},17:{'！':2,'😀':1},18:{'ts':{'t':'timestamp-micros','v':'1704164645000000'},'d':{'t':'date-days','v':'19724'},'a':1},20:{'a':7},21:[5,6],22:{'a':1,'b':2}}
  assert set(v)==set(known)
  for i,y in known.items():assert v[i]==y,(i,str(v[i])[:100],str(y)[:100])
  print(case,'documented 21 rows exact, producer-order exception separately labeled')
 if case=='trino_variant':
  v={z['path'][1]:z['value'] for z in x['decoded']}
  assert len(v)==54 and 0 not in v and v[1]['t']=='variant-null'
  for i,n in {4:42,5:34,6:-34,7:1000,8:-1234,9:100000,10:12345,11:-12345,12:10**10}.items():assert semantic(v[i])==n
  for i,s in {15:'hello',16:'impala',17:'context',18:'home',19:'mobile',20:'Alice',21:'iceberg'}.items():assert semantic(v[i])==s
  assert semantic(v[22])=='x'*102 # actual producer bytes contain 102, label says x100
  assert semantic(v[24])==[1,2,3] and semantic(v[25])==[1,2,3,4,10] and semantic(v[26])==[]
  assert semantic(v[31])=={'age':30,'name':'Alice'} and semantic(v[38])=={'f0':42,'f299':7}
  for i,width,scale,n in [(50,4,2,'314'),(51,4,3,'123456789'),(52,8,9,'-123456789987654321'),(53,16,9,'9876543210123456789')]:
   assert v[i]==dict(t='decimal',width=width,scale=scale,unscaled=n)
  assert v[54]['bits']==struct.pack('<f',-10.11).hex() and v[57]['hex']=='0a0b0c0d'
  for i,d in ((55,datetime.date(2024,11,7)),(56,datetime.date(1957,11,7))):assert int(v[i]['v'])==(d-datetime.date(1970,1,1)).days
  assert int(v[58]['v'])==((12*60+33)*60+54)*1000000+123456 and v[62]['t']=='uuid' and len(v[62]['hex'])==32
  print(case,'independent scalar/compound/decimal/date/time checks exact; long string actual 102 (descriptive label x100), physical widths retained')
