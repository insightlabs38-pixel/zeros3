from pathlib import Path
import hashlib,json,shutil
src=Path('/tmp/zs-resume/studies/2182');d=Path(__file__).parent
for x in json.loads((src/'manifest.json').read_text()):
 p=d/'actual/npm/files'/x['name']/(x['version']+'.tgz');p.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(src/'tar'/x['file'],p)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==x['sha256']
print('11 official pinned package archives')
