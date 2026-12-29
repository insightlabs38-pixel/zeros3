"""Actual SQL semantic compatibility and plan bounds across two local SQLite versions."""
import pathlib,sys,json,sqlite3,hashlib
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3919'))
from readonly_vfs import query,version
sha=lambda b:hashlib.sha256(b).hexdigest()
path=pathlib.Path(sys.argv[1]);raw=path.read_bytes();assert sha(raw)=='b953ab96e0cf83a04d4b595c900b277365db4bf2dac23a8f624f2d65eca0b324'
cases=[
 ('typed-blob',"SELECT id,typeof(body),length(body),hex(substr(body,1,16)) FROM items WHERE id=1024"),
 ('null',"SELECT id,typeof(symbol),quote(symbol),n FROM items WHERE symbol IS NULL ORDER BY id LIMIT 9"),
 ('signed-int',"SELECT id,n,id-n FROM items WHERE id BETWEEN 500 AND 515 ORDER BY id"),
 ('aggregate',"SELECT count(*),sum(n),min(n),max(n),printf('%!.17g',avg(n)) FROM items"),
 ('window',"SELECT id,n,sum(n) OVER (ORDER BY id ROWS BETWEEN 2 PRECEDING AND CURRENT ROW) FROM items WHERE id BETWEEN 90 AND 120 ORDER BY id"),
 ('cover-index',"SELECT id,symbol,n FROM items WHERE symbol='func' ORDER BY n,id LIMIT 25"),
 ('noncover-index',"SELECT id,hex(body) FROM items WHERE symbol='func' ORDER BY n,id LIMIT 25"),
 ('without-rowid',"SELECT id,n,length(body),hex(substr(body,1,8)) FROM keyed WHERE id BETWEEN 2000 AND 2004 ORDER BY id"),
 ('unicode-case',"SELECT 'Å' COLLATE NOCASE='å', 'A' COLLATE NOCASE='a',hex('λ😊'),length('λ😊')"),
 ('blob-zero',"SELECT hex(x'410042'),length(x'410042'),instr(x'410042',x'00')"),
 ('json-values',"SELECT id,json_array(id,symbol,n) FROM items WHERE id BETWEEN 20 AND 25 ORDER BY id"),
 ('json-type',"""SELECT json_extract('{"a":1,"b":null}','$.a'),json_type('{"a":1,"b":null}','$.b')"""),
 ('jsonb',"""SELECT hex(jsonb('{"a":1,"b":2}')),json_extract(jsonb('{"a":1}'),'$.a')"""),
 ('ordered-json-aggregate',"SELECT json_group_array(id ORDER BY n,id) FROM (SELECT id,n FROM items WHERE symbol='func' ORDER BY n,id LIMIT 15)"),
 ('new-unistr',"SELECT unistr('\\u03bb')"),
 ('new-iif-two',"SELECT iif(1,'yes')"),
 ('new-iif-variadic',"SELECT iif(0,'a',1,'b','c')"),
 ('new-jsonb-each',"""SELECT key,value FROM jsonb_each('{"a":1,"b":2}') ORDER BY key""")
]
def union(xs):
 out=[]
 for a,b in sorted(xs):
  if out and a<=out[-1][1]:out[-1]=(out[-1][0],max(b,out[-1][1]))
  else:out.append((a,b))
 return out
def summarize(v):return dict(rows=len(v),sha=sha(json.dumps(v,separators=(',',':')).encode()))
report=[]
with sqlite3.connect('file:'+str(path)+'?mode=ro',uri=True)as c:
 for name,sql in cases:
  entry=dict(name=name,sql=sql)
  try:
   expect=[[None if v is None else str(v)for v in row]for row in c.execute(sql)];entry['new']=summarize(expect)
   entry['new_plan']=[list(r)for r in c.execute('EXPLAIN QUERY PLAN '+sql)]
  except sqlite3.Error as e:entry['new_error']=str(e);expect=None
  try:
   got,trace=query(len(raw),sql,lambda a,n:raw[a:a+n])
   ranges=union(trace);parts=[(a,b,raw[a:b])for a,b in ranges]
   def guard(a,n):
    for lo,hi,b in parts:
     if lo<=a and a+n<=hi:return b[a-lo:a-lo+n]
    raise IOError("unproved range")
   replay,trace2=query(len(raw),sql,guard);assert replay==got and trace2==trace
   plan,_=query(len(raw),'EXPLAIN QUERY PLAN '+sql,lambda a,n:raw[a:a+n])
   entry['old']=summarize(got);entry['old_plan']=plan;entry['source_bytes']=sum(b-a for a,b,_ in parts);entry['same_values']=got==expect
  except IOError as e:entry['old_error']=str(e);entry['same_values']=False
  report.append(entry)
print(json.dumps(dict(new=sqlite3.sqlite_version,old=version(),source=sha(raw),cases=report),sort_keys=True,separators=(',',':')))
