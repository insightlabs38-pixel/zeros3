"""readers.py ZEROS3 WORK [JARS...]: files of many types and layouts, published and read back by pyiceberg, DuckDB and Spark, against the files themselves."""
import sys,uuid,decimal,datetime as dt; sys.path.insert(0,'.')
from lib import *; from spark import session
import polars as pl
W=sys.argv[2]; shutil.rmtree(W,ignore_errors=True); os.makedirs(W); S=Server(sys.argv[1],W+'/s',19303); S.s3.create_bucket(Bucket='lake')
def one(name,tabs,**kw):
    """tabs: path -> writer(path)"""
    d=W+'/'+name; 
    for p,w in tabs.items():
        os.makedirs(os.path.dirname(d+'/'+p),exist_ok=True); w(d+'/'+p)
    S.sync_dir(d,'lake',name+'/'); ser=S.json('capture','create','-name','x','data=s3://lake/'+name)['series']
    r=S.cmd('dataset','publish',*sum([['-'+k,v] for k,v in kw.items()],[]),ser,'s3://tables/'+name,ok=False)
    if r.returncode: print(name,'REFUSED',r.stderr.strip()[-230:]); return
    good[name]=json.loads(r.stdout)
good={}
W_=lambda t,**k:(lambda p:pq.write_table(t,p,**k))
now=[dt.datetime(1969,12,31,23,59,59,123000),None,dt.datetime(2026,5,5,1,2,3,456000)]
one('int96',{'a.parquet':W_(pa.table({'t':pa.array(now,pa.timestamp('us')),'k':[1,2,3]}),use_deprecated_int96_timestamps=True)})
one('ms',{'a.parquet':W_(pa.table({'t':pa.array(now,pa.timestamp('ms')),'k':[1,2,3]}))})
one('ns',{'a.parquet':W_(pa.table({'t':pa.array(now,pa.timestamp('ns'))}))})
one('u32',{'a.parquet':W_(pa.table({'t':pa.array([1,2**32-1],pa.uint32())}))})
one('small',{'a.parquet':W_(pa.table({'a':pa.array([-1,2],pa.int8()),'b':pa.array([1,255],pa.uint8()),'c':pa.array([1,65535],pa.uint16()),'d':pa.array([1,-3],pa.int16())}))})
one('half',{'a.parquet':W_(pa.table({'t':pa.array([1.5,2],pa.float16())}))})
for nm,tt,vv in (('nd',pa.float64(),[1.5]),('ns',pa.string(),['x']),('nb',pa.bool_(),[True]),('nl',pa.list_(pa.int64()),[[1]]),('nt',pa.timestamp('us','UTC'),[now[0]]),('ni',pa.int32(),[5]),('nst',pa.struct([('a',pa.int64())]),[{'a':1}])):
    one(nm,{'a.parquet':W_(pa.table({'t':pa.nulls(3),'k':[1,2,3]})),'b.parquet':W_(pa.table({'t':pa.array(vv,tt),'k':[4]}))})
one('nle',{'a.parquet':W_(pa.table({'t':pa.array([[],None]),'k':[1,2]})),'b.parquet':W_(pa.table({'t':[[1]],'k':[4]}))})
one('null',{'a.parquet':W_(pa.table({'t':pa.nulls(3),'k':[1,2,3]}))})
one('bin',{'a.parquet':W_(pa.table({'u':pa.array([uuid.uuid4().bytes for _ in range(3)],pa.uuid()),'f':pa.array([b'abc',b'def',None],pa.binary(3)),'b':pa.array([b'\xff\x00',b'',None]),'k':[1,2,3]}))})
D=decimal.Decimal
decs=pa.table({'a':pa.array([D('1.25'),D('-9.99'),None],pa.decimal128(5,2)),'b':pa.array([D('123456789012.345'),D('-1.000'),None],pa.decimal128(18,3)),'c':pa.array([D('1'*30),D(-5),None],pa.decimal128(38,0))})
one('dec',{'a.parquet':W_(decs,store_decimal_as_integer=True),'b.parquet':W_(decs)})
one('oldlist',{'a.parquet':W_(pa.table({'l':[[1,None],None,[]],'k':[1,2,3]}),use_compliant_nested_type=False)})
one('deep',{'a.parquet':W_(pa.table({'l':[[{'a':[1,2],'b':{'c':'x'}}],None,[{'a':None,'b':None}]],'k':[1,2,3]})),
            'b.parquet':W_(pa.table({'l':[[{'a':[1,2],'b':{'c':'x','d':1.5}}],None,[]],'k':[1,2,3]}))})
ids=pa.schema([pa.field('a',pa.int64(),metadata={'PARQUET:field_id':'7'}),pa.field('b',pa.string(),metadata={'PARQUET:field_id':'3'})])
one('ids',{'a.parquet':W_(pa.table({'a':[1,2],'b':['x','y']},schema=ids)),'b.parquet':W_(pa.table({'a':[5],'b':['z'],'c':[1.5]}))})
ids2=pa.schema([pa.field('a',pa.int64(),metadata={'PARQUET:field_id':'3'})])
one('idclash',{'a.parquet':W_(pa.table({'a':[1,2],'b':['x','y']},schema=ids)),'b.parquet':W_(pa.table({'a':[5]},schema=ids2))})
one('type',{'a.parquet':W_(pa.table({'a':[1,2]})),'b.parquet':W_(pa.table({'a':['x']}))})
one('widen',{'a.parquet':W_(pa.table({'a':pa.array([1,2],pa.int32()),'f':pa.array([1.5,2],pa.float32()),'d':pa.array([D('1.5')]*2,pa.decimal128(4,1))})),'b.parquet':W_(pa.table({'a':[2**40],'f':[.1],'d':pa.array([D('12345678.5')],pa.decimal128(20,1))}))})
one('both',{'y=2024/a.parquet':W_(pa.table({'y':[2024,2024],'k':[1,2]})),'y=2025/a.parquet':W_(pa.table({'y':[2025],'k':[1]}))})
one('lie',{'y=2024/a.parquet':W_(pa.table({'y':[2024,2025],'k':[1,2]}))})
one('nullpart',{'p=__HIVE_DEFAULT_PARTITION__/a.parquet':W_(pa.table({'k':[1,2]})),'p=a%2Fb/a.parquet':W_(pa.table({'k':[3]})),'p=01/a.parquet':W_(pa.table({'k':[4]}))})
one('mixparts',{'p=1/a.parquet':W_(pa.table({'k':[1,2]})),'a.parquet':W_(pa.table({'k':[3]}))})
one('empty',{'a.parquet':W_(pa.table({'k':pa.array([],pa.int64())})),'b.parquet':W_(pa.table({'k':[1]}))})
one('polars',{'g=a/00.parquet':lambda p:pl.DataFrame({'k':[1,2,None],'s':['a',None,'ü'],'c':pl.Series(['u','v','u'],dtype=pl.Categorical),'dt':[dt.datetime(2026,1,1)]*3}).write_parquet(p)})
def dk(p): duckdb.sql("select i, i%7=0 b, 'v'||i s, i::hugeint h, uuid() u, [i,i+1] l, {'x':i} st, now() t, date '2026-01-01'+i::int d, i/3 f from range(3000) t(i)").write_parquet(p)
one('duck',{'a.parquet':dk})
one('garbage',{'a.parquet':lambda p:open(p,'wb').write(b'PAR1'+b'x'*50+b'PAR1')})
one('csv',{'a.csv':lambda p:open(p,'w').write('a,b')})
one('names',{'a.parquet':W_(pa.table({'a b':[1],'ä.ö':[2],'select':[3],'9x':[4]})),})
one('v2',{'a.parquet':W_(pa.table({'a':list(range(500)),'s':[str(i) for i in range(500)]}),data_page_version='2.0',use_dictionary=False,column_encoding={'a':'DELTA_BINARY_PACKED','s':'DELTA_BYTE_ARRAY'})})
c=duck(S.url); from pyiceberg.table import StaticTable
sp=session(S.url,W,sys.argv[3:]) if len(sys.argv)>3 else None
if sp: sp.sql("create namespace if not exists c.x")
for n,r in good.items():
    ts=truth(W+'/'+n,[]); cols=list(dict.fromkeys(k for t in ts for k in t.column_names)); want=rows_of(ts,cols); res={}
    def t(e,f):
        try: g=canon(f(),cols); res[e]='ok' if g==want else ('WRONG',g[:2],want[:2])
        except Exception as x: res[e]=repr(x)[:260]
    t('pyiceberg',lambda:StaticTable.from_metadata(r['metadata'],props(S.url)).scan().to_arrow())
    t('duckdb',lambda:c.sql(f"from iceberg_scan('{r['location']}')").to_arrow_table())
    if sp: t('spark',lambda:(sp.sql(f"call c.system.register_table('x.{n}','{r['metadata']}')").collect(),sp.sql(f"select * from c.x.{n}").toArrow())[1])
    print(n,res)
S.stop()
