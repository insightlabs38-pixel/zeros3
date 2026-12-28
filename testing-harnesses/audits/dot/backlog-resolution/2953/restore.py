import base64,hashlib,json,pathlib,shutil,sys
root=pathlib.Path(sys.argv[1]);m=json.loads(pathlib.Path(__file__).with_name('manifest.json').read_text())
for name,record in m['arrays'].items():
 dest=root/name
 if dest.exists():print('preserve existing',name);continue
 base=root/record['base'];shutil.copytree(base,dest,ignore=shutil.ignore_patterns('__meta'))
 meta=dest/'__meta';meta.mkdir()
 for f in record['files']:
  sha=f['sha256'];b=(root/m['sources'][sha]).read_bytes() if sha in m['sources'] else base64.b64decode(m['new'][sha])
  assert len(b)==f['size'] and hashlib.sha256(b).hexdigest()==sha
  (meta/f['name']).write_bytes(b)
 print(name,len(record['files']))
