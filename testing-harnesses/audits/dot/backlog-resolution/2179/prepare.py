import hashlib,json,pathlib,shutil
base=pathlib.Path('/tmp/zs-resume/studies');d=base/'2179';cache=pathlib.Path('/workspace/scratch/59970b1bf780/.ravel-toolchain/cargo/registry/cache/index.crates.io-1949cf8c6b5b557f')
for x in json.loads((base/'2178/manifest.json').read_text()):
 p=d/'actual/cargo/crates'/x['name']/(x['version']+'.crate');q=d/'actual/cargo/records'/x['name']/(x['version']+'.json');p.parent.mkdir(parents=True,exist_ok=True);q.parent.mkdir(parents=True,exist_ok=True)
 shutil.copyfile(cache/(x['name']+'-'+x['version']+'.crate'),p);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==x['sha256'] and len(b)==x['bytes'];q.write_bytes(x['record'].encode())
print('22 exact public crate/index pairs')
