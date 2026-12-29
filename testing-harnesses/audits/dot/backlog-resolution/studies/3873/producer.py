"""Actual >64-root physical SQLite branching fixture, pinned real Go documents."""
import hashlib,json,pathlib,shutil,sqlite3,sys
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
root=pathlib.Path(__file__).resolve().parents[1]
pins=json.loads((root/'3870/out/producer.json').read_text())['source_pins']
pins=[x for x in pins if x['bytes']<=8192][:140]
assert len(pins)>=120
def sha(b):return hashlib.sha256(b).hexdigest()
docs=[]
for p in pins:
 b=(base/'zs-dot.xdz0Ui/toolchain/go/src'/p['name']).read_bytes();assert len(b)==p['bytes'] and sha(b)==p['sha'];docs.append((p['name'],b))
rows=[]
def semantic(c):
 h=hashlib.sha256()
 for k,b,stamp,topic in c.execute('SELECT k,b,stamp,topic FROM docs ORDER BY k'):
  for v in (k.encode(),b,str(stamp).encode(),topic.encode()):
   h.update(len(v).to_bytes(8,'little'));h.update(v)
 return h.hexdigest()
def make(parent,branch,depth):
 g=len(rows);target=out/f'root{g:03}.sqlite'
 if target.exists():target.unlink()
 if parent>=0:
  src=out/f'root{parent:03}.sqlite';assert sha(src.read_bytes())==rows[parent]['sha'];shutil.copyfile(src,target)
 with sqlite3.connect(target) as c:
  c.execute('PRAGMA journal_mode=DELETE');c.execute('PRAGMA synchronous=FULL')
  if parent<0:
   c.execute('PRAGMA page_size=4096')
   c.executescript('CREATE TABLE docs(k TEXT PRIMARY KEY,b BLOB NOT NULL,stamp INTEGER NOT NULL,topic TEXT NOT NULL) WITHOUT ROWID;CREATE INDEX bytopic ON docs(topic,stamp);')
   for k,b in docs[:90]:c.execute('INSERT INTO docs VALUES(?,?,?,?)',(k,b,0,k.split('/')[0]))
  else:
   for i in range(5):
    j=(depth*11+branch*17+i*7)%90;k,b=docs[j]
    c.execute('UPDATE docs SET stamp=?,topic=? WHERE k=?',(g,docs[(j+g)%len(docs)][0].split('/')[0],k))
   for i in range(2+(depth%4==0)*3):
    j=(depth*7+branch*13+i*3)%90;c.execute('DELETE FROM docs WHERE k=?',(docs[j][0],))
    k,b=docs[90+(g*11+i*5)%(len(docs)-90)]
    c.execute('INSERT OR REPLACE INTO docs VALUES(?,?,?,?)',(k,b,g,k.split('/')[0]))
   if depth%3==0:
    for i in range(3):
     k,b=docs[(g*13+i*7)%90];c.execute('INSERT OR REPLACE INTO docs VALUES(?,?,?,?)',(k,b,g,k.split('/')[0]))
  c.commit()
  if parent>=0 and depth in (8,16):c.execute('VACUUM')
  c.commit();assert c.execute('PRAGMA quick_check').fetchone()==('ok',)
  sem=semantic(c);n=c.execute('SELECT count(*) FROM docs').fetchone()[0]
 # sqlite context transaction completed; use immutable independent physical reopen.
 raw=target.read_bytes();assert len(raw)%4096==0 and raw[:16]==b'SQLite format 3\x00'
 with sqlite3.connect(f'file:{target}?mode=ro&immutable=1',uri=True) as rd:
  assert rd.execute('PRAGMA quick_check').fetchone()==('ok',) and semantic(rd)==sem
 if parent>=0:assert sha((out/f'root{parent:03}.sqlite').read_bytes())==rows[parent]['sha']
 rows.append(dict(id=g,parent=parent,branch=branch,depth=depth,sha=sha(raw),bytes=len(raw),semantic=sem,rows=n))
 return g
x=make(-1,0,0)
for i in range(1,17):x=make(x,0,i)
for branch,anchor in enumerate((0,4,8,12,16),1):
 x=anchor
 for i in range(1,17):x=make(x,branch,i)
assert len(rows)==97
print(json.dumps(dict(source_pins=pins,sqlite=sqlite3.sqlite_version,roots=rows),sort_keys=True,separators=(',',':')))
