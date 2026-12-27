import pathlib,json,hashlib,sqlite3
d=pathlib.Path(__file__).resolve().parent
manifests=sorted(pathlib.Path('/tmp/zs-resume/studies/2042/data').glob('*/manifest.json'))
rows=[]
for p in manifests:
 m=json.loads(p.read_text())
 for arm in ['parent','target']:
  for x in m[arm]['files']:
   raw=pathlib.Path(x['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==x['sha256']
   rows.append((m['pair'],arm,x['path'],x['sha256'],raw))
out=[]
for page in [4096,16384]:
 path=d/'data'/f'source-index-{page}.sqlite'
 if path.exists():path.unlink()
 c=sqlite3.connect(path);c.execute(f'PRAGMA page_size={page}');c.execute('PRAGMA journal_mode=DELETE');c.execute('PRAGMA synchronous=FULL')
 c.execute('CREATE TABLE sources(pair TEXT, rev TEXT, path TEXT, digest TEXT, body BLOB, PRIMARY KEY(pair,rev,path)) WITHOUT ROWID')
 c.execute('CREATE INDEX digest_index ON sources(digest)');c.executemany('INSERT INTO sources VALUES(?,?,?,?,?)',rows)
 c.execute('CREATE TABLE metadata(name TEXT PRIMARY KEY, value TEXT)');c.executemany('INSERT INTO metadata VALUES(?,?)',[(str(i),str(n)) for i,n in enumerate(sorted({r[0] for r in rows}))])
 c.commit();c.execute('VACUUM')
 assert c.execute('PRAGMA integrity_check').fetchall()==[('ok',)]
 assert c.execute('SELECT COUNT(*) FROM sources').fetchone()[0]==len(rows)
 size=c.execute('PRAGMA page_size').fetchone()[0];count=c.execute('PRAGMA page_count').fetchone()[0];c.close()
 out.append(dict(file=str(path),sqlite=sqlite3.sqlite_version,page=size,pages=count,rows=len(rows),bytes=path.stat().st_size,sha256=hashlib.file_digest(open(path,'rb'),'sha256').hexdigest()))
(d/'manifest.json').write_text(json.dumps(out,indent=2));print(json.dumps(out,indent=2))
