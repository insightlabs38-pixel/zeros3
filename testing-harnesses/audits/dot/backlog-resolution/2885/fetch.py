import base64,hashlib,json,pathlib,sys,urllib.request
p=pathlib.Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
blobs={'bgziptest.txt':'a086a51fc100194fdab07f509912f8a98167e59e','bgziptest.txt.gz':'dc433df327bdb62ac610327e27f4be1598e4667f','bgziptest.txt.gz.gzi':'3bc450e0162faa88d44c042022084a0402ac140a'}
for name,sha in blobs.items():
 with urllib.request.urlopen('https://api.github.com/repos/samtools/htslib/git/blobs/'+sha,timeout=20) as f:r=json.load(f)
 b=base64.b64decode(r['content'])
 assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==sha
 p.joinpath(name).write_bytes(b)
 print(name,sha,len(b),hashlib.sha256(b).hexdigest())
