import hashlib,pathlib,json
p=pathlib.Path(__file__).with_name('fixtures')/'demo.sendstream';z=p.read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest()
assert hashlib.sha1(b'blob '+str(len(z)).encode()+b'\0'+z).hexdigest()=='5b7e9e9b3715eb371ec2b9fae0f5e4ee48d3e704' and sha(z)=='bb6b5182430de101adbc3f77035f13b15ab180ee3f3028b95f2ea50888ce0827'
print(json.dumps(dict(url='https://raw.githubusercontent.com/vmagro/sendstream_parser/main/sendstream_parser/testdata/demo.sendstream',treeSHA='adc8b676bcf4df562f0e121cfacda46a90c09dd0',blobSHA='5b7e9e9b3715eb371ec2b9fae0f5e4ee48d3e704',sha=sha(z),bytes=len(z),version=1),separators=(',',':')))
