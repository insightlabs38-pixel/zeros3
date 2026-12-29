import json,sys,pathlib,sqlite3,hashlib
m=json.load(open(sys.argv[1]));stage=next(x for x in m['stages'] if x['stage']==sys.argv[2]);p=pathlib.Path(sys.argv[3])
def sha(b):return hashlib.sha256(b).hexdigest()
for f in stage['files']:
 b=(p/f['name']).read_bytes();assert len(b)==f['size'] and sha(b)==f['sha'],f
c=sqlite3.connect(p/'db.sqlite');assert c.execute('PRAGMA integrity_check').fetchone()[0]=='ok'
rows=[[n,sha(b),r]for n,b,r in c.execute('SELECT name,body,rev FROM source ORDER BY name')];assert rows==stage['rows'];c.close()
print(stage['stage'],stage['semantic_sha'],len(rows))
