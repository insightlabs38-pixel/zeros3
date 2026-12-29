"""Deterministic second SQLite physical history, using actual Go source docs."""
import hashlib,json,pathlib,sqlite3,sys
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
src=base/'zs-dot.xdz0Ui/toolchain/go/src'
paths=[p for p in sorted(src.glob('**/*.go')) if p.is_file() and 512<=p.stat().st_size<=32768]
paths=paths[::max(1,len(paths)//420)][:420]
assert len(paths)>=400
docs=[(p.relative_to(src).as_posix(),p.read_bytes()) for p in paths]
pins=[dict(name=k,sha=hashlib.sha256(v).hexdigest(),bytes=len(v)) for k,v in docs]
db=out/'live.sqlite'
if db.exists():db.unlink()
def digest(c):
 h=hashlib.sha256()
 for k,b,stamp,topic in c.execute("SELECT k,b,stamp,topic FROM docs ORDER BY k"):
  for v in (k.encode(),b,str(stamp).encode(),topic.encode()):
   h.update(len(v).to_bytes(8,'little'));h.update(v)
 return h.hexdigest()
c=sqlite3.connect(db)
c.execute('PRAGMA page_size=4096');c.execute('PRAGMA journal_mode=DELETE');c.execute('PRAGMA synchronous=FULL')
c.executescript('CREATE TABLE docs(k TEXT PRIMARY KEY,b BLOB NOT NULL,stamp INTEGER NOT NULL,topic TEXT NOT NULL) WITHOUT ROWID;CREATE INDEX bytopic ON docs(topic,stamp);')
def put(i,g):
 k,b=docs[i];c.execute('INSERT OR REPLACE INTO docs VALUES (?,?,?,?)',(k,b,g,k.split('/')[0]))
for i in range(240):put(i,0)
c.commit()
cuts=[]
for g in range(13):
 if g:
  for i in range(12+(g%4)*3):
   j=(g*17+i*9)%240
   c.execute('UPDATE docs SET stamp=?,topic=? WHERE k=?',(g,docs[(j+g)%len(docs)][0].split('/')[0],docs[j][0]))
  for i in range(4 if g%3 else 16):
   j=(g*11+i*7)%240;c.execute('DELETE FROM docs WHERE k=?',(docs[j][0],))
   put(240+(g*13+i)%160,g)
  if g in (3,8):
   for i in range(10):put((g*7+i)%240,g)
  c.commit()
  if g in (6,12):c.execute('VACUUM')
 c.commit()
 assert c.execute('PRAGMA quick_check').fetchone()==('ok',)
 sem=digest(c);rows=c.execute('SELECT count(*) FROM docs').fetchone()[0]
 raw=db.read_bytes();assert raw[:16]==b'SQLite format 3\x00' and len(raw)%4096==0
 target=out/f'cut{g:02}.sqlite';target.write_bytes(raw)
 with sqlite3.connect(f'file:{target}?mode=ro&immutable=1',uri=True) as rd:
  assert rd.execute('PRAGMA quick_check').fetchone()==('ok',) and digest(rd)==sem
 cuts.append(dict(cut=g,bytes=len(raw),sha=hashlib.sha256(raw).hexdigest(),semantic=sem,rows=rows))
c.close();db.unlink()
print(json.dumps(dict(sqlite=sqlite3.sqlite_version,source_pins=pins,cuts=cuts),sort_keys=True,separators=(',',':')))
