"""Actual SQLite WAL branching from a quiescent committed app cut. No VM live snapshot claim."""
import hashlib,json,pathlib,shutil,sqlite3,sys,tempfile
base=pathlib.Path(sys.argv[1]);source=base/'zs-dot.xdz0Ui/toolchain/go/src';out=base/(sys.argv[2] if len(sys.argv)>2 else 'zs-wal3747');out.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
files=sorted([p for p in source.rglob('*.go') if p.is_file() and 1024<=p.stat().st_size<=8192],key=lambda p:sha(p.relative_to(source).as_posix().encode()))[:256]
docs=[(p.relative_to(source).as_posix(),p.read_bytes()) for p in files]
assert len(docs)==256
def rows(c):
 r=c.execute('SELECT name,body,rev FROM source ORDER BY name').fetchall()
 return [[name,sha(body),rev] for name,body,rev in r]
def configure(c):
 assert c.execute('PRAGMA journal_mode=WAL').fetchone()[0]=='wal';c.execute('PRAGMA wal_autocheckpoint=0');c.execute('PRAGMA synchronous=FULL')
stages=[]
def record(c,dir,name,parent):
 c.commit()
 assert c.execute('PRAGMA integrity_check').fetchone()[0]=='ok'
 snapshot=out/name;snapshot.mkdir(exist_ok=True)
 receipt=[]
 for n in ['db.sqlite','db.sqlite-wal']:
  data=(dir/n).read_bytes();assert data
  (snapshot/n).write_bytes(data);receipt.append(dict(name=n,size=len(data),sha=sha(data)))
 want=rows(c)
 # External SQLite opens private copy of DB+WAL and checks committed data.
 with tempfile.TemporaryDirectory(dir=out)as tmp:
  p=pathlib.Path(tmp)
  for n in ['db.sqlite','db.sqlite-wal']:shutil.copyfile(snapshot/n,p/n)
  q=sqlite3.connect(p/'db.sqlite');assert q.execute('PRAGMA integrity_check').fetchone()[0]=='ok';assert rows(q)==want;q.close()
 stages.append(dict(stage=name,parent=parent,files=receipt,rows=want,semantic_sha=sha(json.dumps(want,separators=(',',':')).encode())))
with tempfile.TemporaryDirectory(dir=out)as tmp:
 p=pathlib.Path(tmp);c=sqlite3.connect(p/'db.sqlite');c.execute('PRAGMA page_size=4096');configure(c)
 c.execute('CREATE TABLE source(name TEXT PRIMARY KEY,body BLOB NOT NULL,rev INTEGER NOT NULL) WITHOUT ROWID')
 c.executemany('INSERT INTO source VALUES(?,?,0)',docs);c.commit();c.execute('PRAGMA wal_checkpoint(TRUNCATE)')
 for i,(n,b) in enumerate(docs[:16]):c.execute('UPDATE source SET body=?,rev=1 WHERE name=?',(b+b'\n// checkpoint-one\n',n))
 record(c,p,'base','');c.close()
for branch,positions in [('left',range(8,24)),('right',range(16,32))]:
 with tempfile.TemporaryDirectory(dir=out)as tmp:
  p=pathlib.Path(tmp)
  for n in ['db.sqlite','db.sqlite-wal']:shutil.copyfile(out/'base'/n,p/n)
  c=sqlite3.connect(p/'db.sqlite');configure(c)
  for i in positions:
   n,b=docs[i];c.execute('UPDATE source SET body=?,rev=2 WHERE name=?',(b+branch.encode(),n))
  record(c,p,branch,'base')
  c.execute('PRAGMA wal_checkpoint(TRUNCATE)')
  for i in list(positions)[::4]:
   n,b=docs[i];c.execute('UPDATE source SET body=?,rev=3 WHERE name=?',(b+branch.encode()*3,n))
  record(c,p,branch+'-checkpoint',branch);c.close()
assert len({x['semantic_sha']for x in stages})==5
# A deliberately mismatched source pair need not be corrupt, but must not be treated as the intended app cut.
with tempfile.TemporaryDirectory(dir=out)as tmp:
 p=pathlib.Path(tmp);shutil.copyfile(out/'left-checkpoint/db.sqlite',p/'db.sqlite');shutil.copyfile(out/'right-checkpoint/db.sqlite-wal',p/'db.sqlite-wal')
 c=sqlite3.connect(p/'db.sqlite')
 try:
  got=rows(c);assert got!=stages[3]['rows'] and got!=stages[4]['rows']
  mixed='different committed semantic state'
 except sqlite3.DatabaseError:mixed='SQLite refused mixed state'
 finally:c.close()
print(json.dumps(dict(sqlite=sqlite3.sqlite_version,source_sha=sha(json.dumps([[n,sha(b)]for n,b in docs],separators=(',',':')).encode()),stages=stages,mixed_pair=mixed),sort_keys=True,separators=(',',':')))
