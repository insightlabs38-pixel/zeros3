import hashlib,json,pathlib,sys
# Read-only verification of hydrated active study inputs. A mismatch is a
# recovery warning for that study, never permission to overwrite or skip it.
manifest=pathlib.Path('recovery-support/active-inputs-20261228T1900.json');rows=json.load(manifest.open())['rows'];bad=[]
for row in rows:
 p=pathlib.Path(row['local'])
 if not p.is_file():bad.append(dict(path=str(p),remote=row['remote'],expected=row['sha'],reason='missing'));continue
 b=p.read_bytes();sha=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
 if sha!=row['sha']:bad.append(dict(path=str(p),remote=row['remote'],expected=row['sha'],actual=sha,reason='content mismatch; check subsequent checkpoint for superseding input'))
print(json.dumps(dict(checked=len(rows),mismatch=bad),indent=2))
sys.exit(bool(bad))
