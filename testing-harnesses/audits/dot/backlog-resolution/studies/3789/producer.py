"""Real SQLite checkpoint sequence, deterministic physical DB bytes."""
import hashlib,json,pathlib,sqlite3,shutil,tempfile,sys
source=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
with tempfile.TemporaryDirectory(dir=out)as tmp:
 p=pathlib.Path(tmp);shutil.copyfile(source/'db.sqlite',p/'db.sqlite');shutil.copyfile(source/'db.sqlite-wal',p/'db.sqlite-wal')
 c=sqlite3.connect(p/'db.sqlite');c.execute('PRAGMA wal_autocheckpoint=0');c.execute('PRAGMA synchronous=FULL')
 docs=c.execute('SELECT name,body FROM source ORDER BY name').fetchall();assert len(docs)==256
 for cut in range(17):
  if cut:
   selected=[(cut*13+i*17)%256 for i in range(1+(cut%7))]
   for i in selected:
    n,b=docs[i];c.execute('UPDATE source SET body=?,rev=? WHERE name=?',(b+f'\n// exact history {cut}\n'.encode(),cut+3,n))
   c.commit()
  q=c.execute('PRAGMA wal_checkpoint(TRUNCATE)').fetchone();assert q==(0,0,0),q
  assert c.execute('PRAGMA integrity_check').fetchone()[0]=='ok'
  b=(p/'db.sqlite').read_bytes();f=out/f'cut{cut:02}.sqlite';f.write_bytes(b)
  semantic=sha(json.dumps([[n,sha(v),r]for n,v,r in c.execute('SELECT name,body,rev FROM source ORDER BY name')],separators=(',',':')).encode())
  d=sqlite3.connect(f.as_uri()+'?immutable=1',uri=True);assert d.execute('PRAGMA integrity_check').fetchone()[0]=='ok';assert sha(json.dumps([[n,sha(v),r]for n,v,r in d.execute('SELECT name,body,rev FROM source ORDER BY name')],separators=(',',':')).encode())==semantic;d.close()
  rows.append(dict(cut=cut,bytes=len(b),sha=sha(b),semantic=semantic))
 c.close()
print(json.dumps(rows,sort_keys=True,separators=(',',':')))
