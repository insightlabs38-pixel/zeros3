from pathlib import Path
import hashlib,sqlite3,tempfile,os,sys,datetime,json,subprocess,email.utils
UTC=datetime.timezone.utc
def h(b):return hashlib.sha256(b).hexdigest()
def expiry(now,days):
 d=datetime.datetime.fromtimestamp(now,UTC).replace(hour=0,minute=0,second=0,microsecond=0)+datetime.timedelta(days=days+1)
 return int(d.timestamp())
class State:
 def __init__(self,root):
  self.root=Path(root);self.db=sqlite3.connect(self.root/'model.db')
  self.db.execute('pragma journal_mode=wal');self.db.execute('pragma synchronous=full')
  self.db.executescript('''CREATE TABLE IF NOT EXISTS v(bucket TEXT,k TEXT,vid TEXT,manifest TEXT,pack TEXT,off INTEGER,n INTEGER,sha TEXT,class TEXT,deadline INTEGER,PRIMARY KEY(bucket,k,vid));
  CREATE TABLE IF NOT EXISTS cur(bucket TEXT,k TEXT,vid TEXT,PRIMARY KEY(bucket,k));
  CREATE TABLE IF NOT EXISTS job(bucket TEXT,k TEXT,vid TEXT,manifest TEXT,attempt INTEGER,status TEXT,days INTEGER,expires INTEGER,PRIMARY KEY(bucket,k,vid));''')
  self.transferred=0
 def close(self):self.db.close()
 def add(self,b,k,v,manifest,pack,off,data,cls,deadline=None):
  with self.db:
   self.db.execute('INSERT INTO v VALUES(?,?,?,?,?,?,?,?,?,?)',(b,k,v,manifest,pack,off,len(data),h(data),cls,deadline))
   self.db.execute('INSERT OR REPLACE INTO cur VALUES(?,?,?)',(b,k,v))
 def resolve(self,b,k,v,now):
  if v is None:
   row=self.db.execute('SELECT vid FROM cur WHERE bucket=? AND k=?',(b,k)).fetchone();v=row[0] if row else None
  row=self.db.execute('SELECT vid,manifest,pack,off,n,sha,class,deadline FROM v WHERE bucket=? AND k=? AND vid=?',(b,k,v)).fetchone()
  return row if row and (row[7] is None or now<row[7]) else None
 def job(self,b,k,v):
  return self.db.execute('SELECT manifest,attempt,status,days,expires FROM job WHERE bucket=? AND k=? AND vid=?',(b,k,v)).fetchone()
 def request(self,b,k,v,days,now):
  with self.db:
   row=self.resolve(b,k,v,now)
   if row is None:return 404,None
   if row[6] not in ('GLACIER','DEEP_ARCHIVE'):return 400,None
   assert isinstance(days,int) and days>0
   v,m=row[:2];j=self.job(b,k,v)
   if j and j[0]==m and j[2]=='pending':return 409,j[1]
   if j and j[0]==m and j[2]=='available' and now<j[4]:
    self.db.execute('UPDATE job SET days=?,expires=? WHERE bucket=? AND k=? AND vid=?',(days,expiry(now,days),b,k,v));return 200,j[1]
   seq=(j[1]+1) if j else 1
   self.db.execute('INSERT OR REPLACE INTO job VALUES(?,?,?,?,?,?,?,NULL)',(b,k,v,m,seq,'pending',days))
   return 202,seq
 def stage(self,pack):
  dest=self.root/'cache'/pack
  if dest.exists() and h(dest.read_bytes())==pack:return 0
  data=(self.root/'remote'/pack).read_bytes();assert h(data)==pack
  tmp=dest.with_suffix('.stage')
  with tmp.open('wb') as f:f.write(data);f.flush();os.fsync(f.fileno())
  os.replace(tmp,dest);fd=os.open(dest.parent,os.O_DIRECTORY);os.fsync(fd);os.close(fd)
  self.transferred+=len(data);return len(data)
 def finish(self,b,k,v,attempt,now,cut=False):
  row=self.resolve(b,k,v,now);j=self.job(b,k,v)
  if not row or not j or j[:3]!=(row[1],attempt,'pending'):return False
  self.stage(row[2])
  if cut:os._exit(73)
  # Recheck identity and job at decision, not just before transfer.
  with self.db:
   row2=self.resolve(b,k,v,now);j2=self.job(b,k,v)
   if row2!=row or j2!=j:return False
   self.db.execute('UPDATE job SET status=?,expires=? WHERE bucket=? AND k=? AND vid=? AND attempt=?',('available',expiry(now,j[3]),b,k,v,attempt))
  return True
 def head(self,b,k,v,now):
  row=self.resolve(b,k,v,now)
  if not row:return 404,None,None
  j=self.job(b,k,row[0]);hdr=None
  if j and j[0]==row[1]:
   if j[2]=='pending':hdr='ongoing-request="true"'
   elif j[2]=='available' and now<j[4]:
    hdr='ongoing-request="false", expiry-date="'+email.utils.format_datetime(datetime.datetime.fromtimestamp(j[4],UTC),usegmt=True)+'"'
  return 200,row[6],hdr
 def get(self,b,k,v,now):
  row=self.resolve(b,k,v,now)
  if not row:return 404,None
  if row[6] in ('GLACIER','DEEP_ARCHIVE'):
   j=self.job(b,k,row[0])
   if not j or j[0]!=row[1] or j[2]!='available' or now>=j[4]:return 403,None
   path=self.root/'cache'/row[2]
  else:path=self.root/'remote'/row[2]
  if not path.exists():return 503,None
  with path.open('rb') as f:f.seek(row[3]);data=f.read(row[4])
  assert h(data)==row[5];return 200,data
 def delete(self,b,k,v):
  with self.db:
   self.db.execute('DELETE FROM v WHERE bucket=? AND k=? AND vid=?',(b,k,v))
   self.db.execute('DELETE FROM job WHERE bucket=? AND k=? AND vid=?',(b,k,v))
   self.db.execute('DELETE FROM cur WHERE bucket=? AND k=? AND vid=?',(b,k,v))
def report(label,**kw):print(json.dumps(dict(case=label,**kw),sort_keys=True),flush=True)
if sys.argv[1:2]==['cut']:
 s=State(sys.argv[2]);s.finish('b','object','v1',1,1700000124,cut=True);raise AssertionError
base=Path(__file__).resolve().parents[2]
source=(base/'owner243/zeros3.go').read_bytes()
second=(base/'fixtures/iceberg5053/deletion-vector-parquet-data/data/a.parquet').read_bytes()
pack=source+second;pid=h(pack);now=1700000000
with tempfile.TemporaryDirectory(prefix='zs-archive-restore-reference-') as td:
 d=Path(td);(d/'remote').mkdir();(d/'cache').mkdir();(d/'remote'/pid).write_bytes(pack)
 s=State(d);s.add('b','object','v1','m1',pid,0,source,'GLACIER')
 s.add('b','object','v2','m2',pid,len(source),second,'DEEP_ARCHIVE')
 s.add('b','same-bytes','v3','m3',pid,0,source,'DEEP_ARCHIVE')
 s.add('b','hot-alias','v4','m4',pid,0,source,'STANDARD')
 assert s.get('b','object','v1',now)==(403,None)
 assert s.get('b','hot-alias',None,now)==(200,source)
 assert s.head('b','object','v1',now)==(200,'GLACIER',None)
 assert s.request('b','object','v1',1,now)==(202,1)
 assert s.request('b','object','v1',2,now+1)==(409,1)
 assert s.head('b','object','v1',now)==(200,'GLACIER','ongoing-request="true"')
 s.close()
 cut=subprocess.run([sys.executable,__file__,'cut',td]);assert cut.returncode==73
 s=State(d);assert (d/'cache'/pid).exists()
 assert s.get('b','object','v1',now+125)==(403,None)
 assert s.finish('b','object','v1',1,now+125) and s.transferred==0
 assert s.get('b','object','v1',now+125)==(200,source)
 assert s.get('b','object',None,now+125)==(403,None)
 assert s.get('b','same-bytes',None,now+125)==(403,None)
 report('after-stage-process-cut',source_bytes=len(source),pack_bytes=len(pack),pack_sha=pid,original_source_sha=h(source),reused_pack=True,other_version_same_pack_blocked=True,same_digest_other_version_blocked=True)
 assert s.request('b','object',None,3,now+126)==(202,1)
 assert s.finish('b','object','v2',1,now+127) and s.transferred==0
 assert s.get('b','object',None,now+127)==(200,second)
 assert s.request('b','object','v1',1,now+128)==(200,1)
 ex=expiry(now+128,1)
 assert s.get('b','object','v1',ex-1)==(200,source)
 assert s.get('b','object','v1',ex)==(403,None)
 assert s.get('b','object','v2',ex)==(200,second)
 report('shared-physical-copy-independent-version-expiry',v1_expiry=ex,v2_expiry=expiry(now+127,3),total_pack_transfer_bytes=len(pack),second_restore_fetch_bytes=0)
 assert s.request('b','object','v1',1,ex)==(202,2)
 assert not s.finish('b','object','v1',1,ex+1)
 s.delete('b','object','v1');assert not s.finish('b','object','v1',2,ex+2)
 assert s.get('b','object','v1',ex+3)==(404,None)
 assert s.get('b','object','v2',ex+3)==(200,second)
 s.add('b','short','v5','m5',pid,0,source,'GLACIER',deadline=ex+20)
 assert s.request('b','short',None,3,ex+4)==(202,1)
 assert s.finish('b','short','v5',1,ex+5)
 assert s.get('b','short',None,ex+19)==(200,source)
 assert s.get('b','short',None,ex+20)==(404,None)
 s.close();s=State(d)
 assert s.get('b','object','v2',ex+21)==(200,second)
 assert s.get('b','same-bytes',None,ex+21)==(403,None)
 report('stale-job-version-and-lifecycle-controls',stale_attempt_refused=True,deleted_version_refused=True,expiration_overrides_restore=True,reopened_exact=True)
 s.close()
