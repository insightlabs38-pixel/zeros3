"""Actual historical SQLite query pages and exact cross-root body identity (reference)."""
import sys,pathlib,sqlite3,shutil,json,hashlib,re
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3919'))
from experiment import run,source,queries,union,query,sha
def run_history(directory):
 sourceDir=directory/'original';sourceDir.mkdir(exist_ok=True)
 first=run(sourceDir)
 prev=sourceDir/'4096.db';files=[];results=[]
 cases=[('point-updated','SELECT id,n,hex(body) FROM items WHERE id=901'),('absent','SELECT id FROM items WHERE id=1000000'),('range','SELECT id,n FROM items WHERE id BETWEEN 890 AND 920 ORDER BY id'),('cover','SELECT id,symbol,n FROM items WHERE symbol=\'func\' ORDER BY n,id LIMIT 20'),('noncover','SELECT id,hex(body) FROM items WHERE symbol=\'func\' ORDER BY n,id LIMIT 20'),('overflow','SELECT id,hex(body) FROM items WHERE id=1024'),('scan','SELECT count(*) FROM items WHERE instr(body,\'return\')>0')]
 seen=set();priorRoot=set();allPages=set();base=4096
 for g,mode in enumerate(('base','edit','append','delete-vacuum')):
  path=directory/f'{g}-{mode}.db';shutil.copyfile(prev,path);c=sqlite3.connect(path)
  if mode=='edit':
   for i in range(880,944):
    b=source[300000+i*13:300000+i*13+75];token=next(iter(re.findall(rb'\w+',b)),b'').decode('ascii',errors='ignore')
    c.execute('UPDATE items SET symbol=?,n=?,body=? WHERE id=?',(token,len(b),b,i));c.execute('UPDATE keyed SET n=?,body=? WHERE id=?',(len(b),b,i))
   c.commit()
  elif mode=='append':
   for i in range(16384,16448):
    b=source[500000+i*17:500000+i*17+80];token=next(iter(re.findall(rb'\w+',b)),b'').decode('ascii',errors='ignore')
    c.execute('INSERT INTO items VALUES(?,?,?,?)',(i,token,len(b),b));c.execute('INSERT INTO keyed VALUES(?,?,?)',(i,len(b),b))
   c.commit()
  elif mode=='delete-vacuum':
   c.execute('DELETE FROM items WHERE id BETWEEN 500 AND 700');c.execute('DELETE FROM keyed WHERE id BETWEEN 500 AND 700');c.commit();c.execute('VACUUM')
  assert c.execute('PRAGMA integrity_check').fetchone()==('ok',);c.close();raw=path.read_bytes();assert len(raw)%base==0
  identities=[sha(raw[i:i+base])for i in range(0,len(raw),base)]
  current=set(identities)
  files.append(dict(file=path.name,size=len(raw),sha=sha(raw),generation=g,mode=mode,pages=len(identities),prior_page_bodies=len(current&allPages)))
  local=set()
  with sqlite3.connect('file:'+str(path)+'?mode=ro',uri=True)as stock:
   for name,sql in cases:
    expected=[[None if v is None else str(v)for v in r]for r in stock.execute(sql)]
    got,trace=query(len(raw),sql,lambda a,n:raw[a:a+n]);assert got==expected
    parts=[(a,b,raw[a:b])for a,b in union(trace)]
    def guarded(a,n):
     for lo,hi,v in parts:
      if lo<=a and a+n<=hi:return v[a-lo:a-lo+n]
     raise IOError('unproved range')
    got2,trace2=query(len(raw),sql,guarded);assert got2==expected and trace2==trace
    # Cover partial header reads with complete database pages; compare exact content, not offsets.
    pageidx=sorted({k for a,b in trace for k in range(a//base,(b-1)//base+1)})
    pagekeys={identities[k]for k in pageidx}
    results.append(dict(file=path.name,mode=mode,query=name,sql=sql,rows=len(expected),value_sha=sha(json.dumps(expected,separators=(',',':')).encode()),source_bytes=sum(b-a for a,b,_ in parts),page_bytes=len(pageidx)*base,local_new_bytes=len(pagekeys-local)*base,history_new_bytes=len(pagekeys-seen)*base,prior_root_reuse_bytes=len(pagekeys&priorRoot)*base,ranges=[dict(offset=a,length=b-a,sha=sha(v))for a,b,v in parts]))
    local.update(pagekeys);seen.update(pagekeys)
  priorRoot=local;allPages.update(current);prev=path
 return dict(files=files,results=results)
if __name__=='__main__':print(json.dumps(run_history(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
