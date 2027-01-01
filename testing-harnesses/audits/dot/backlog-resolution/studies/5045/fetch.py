import hashlib,json,pathlib,urllib.request
r=pathlib.Path(__file__).resolve().parents[2];out=r/'fixtures/puffin5045';out.mkdir(exist_ok=True)
sources=[
 ('apache/iceberg-go','main','puffin/testdata/deletion-vector-v1.puffin','go-dv.puffin','160e36279ed83938708ab2d654c4bb2df6683d46'),
 ('apache/iceberg-go','main','puffin/testdata/deletion-vector-v1-payload.bin','go-dv-payload.bin','80829fae22c3f39f2d1b6e3bab0a4222ca13c433'),
 ('apache/iceberg-go','main','puffin/testdata/README.md','go-fixture-readme.md','93bb9fbec0a0a9a6c507178708bb8ac7f5ad9dfe'),
 ('apache/iceberg-go','main','puffin/dv_golden_test.go','go-dv-golden-test.go','582cd10b02067488a0ea3145acba1a83e4ac3f23'),
 ('apache/iceberg-python','main','tests/table/deletion_vector/v1/deletion-vector.bin','python-dv-payload.bin','1366c998089300b3486b1b09eba04891b75013c2'),
 ('apache/iceberg-python','main','tests/table/deletion_vector/v1/packed-deletion-vectors.bin','python-packed.bin','628c8d2a6683671ab395b458fc3448dd07a7e808'),
 ('apache/iceberg-python','main','tests/table/test_deletion_vector.py','python-dv-test.py','ab78ae06eb7f3bdef48d723bd4084a5a81b7dcef'),
 ('apache/iceberg-rust','main','crates/iceberg/testdata/puffin/java-generated/empty-puffin-uncompressed.bin','java-empty.puffin','142b45bd4ebe0b865064ef874325ff1c94399bb1'),
 ('apache/iceberg-rust','main','crates/iceberg/testdata/puffin/java-generated/sample-metric-data-uncompressed.bin','java-metric.puffin','ab8da13822c55c573b8ba925eb9ebbc33cd87f28'),
 ('apache/iceberg-rust','main','crates/iceberg/testdata/puffin/java-generated/sample-metric-data-compressed-zstd.bin','java-metric-zstd.puffin','ac8b69c76e5770823137232c7b84d8a9e4903977')]
pins={'apache/iceberg-go': '9900a0432cd63fa3f26cd265e100bdc147d46561', 'apache/iceberg-python': '0653b38d5a83d27233beb618d53521d873977378', 'apache/iceberg-rust': '222ce2cc59b18ec268ab4f291eaac6d912913a8d'}
for repo,branch,path,local,blob in sources:
 if repo not in pins:pins[repo]=json.load(urllib.request.urlopen('https://api.github.com/repos/'+repo+'/commits/'+branch,timeout=30))['sha']
 url='https://raw.githubusercontent.com/'+repo+'/'+pins[repo]+'/'+path
 b=urllib.request.urlopen(url,timeout=40).read()
 assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==blob,(local,'git blob differs')
 (out/local).write_bytes(b)
 print(json.dumps(dict(kind='fixture',repo=repo,commit=pins[repo],path=path,file=local,git_blob=blob,sha256=hashlib.sha256(b).hexdigest(),size=len(b),url=url),sort_keys=True),flush=True)
x=json.load(urllib.request.urlopen('https://pypi.org/pypi/pyroaring/1.2.0/json',timeout=30))
w=next(y for y in x['urls'] if 'cp312' in y['filename'] and 'manylinux' in y['filename'] and 'x86_64' in y['filename']);b=urllib.request.urlopen(w['url'],timeout=60).read()
assert len(b)==w['size'] and hashlib.sha256(b).hexdigest()==w['digests']['sha256']
p=pathlib.Path('/tmp')/w['filename'];p.write_bytes(b)
print(json.dumps(dict(kind='external_producer',model='pyroaring',version='1.2.0',file=w['filename'],sha256=w['digests']['sha256'],size=w['size'],url=w['url']),sort_keys=True),flush=True)
