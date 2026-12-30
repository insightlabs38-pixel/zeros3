import pathlib,sys,hashlib,json,urllib.request
p=pathlib.Path(sys.argv[1]);url='https://repo.maven.apache.org/maven2/org/apache/orc/orc-tools/2.3.1/orc-tools-2.3.1-uber.jar';h=hashlib.sha256();s=hashlib.sha1();n=0
with urllib.request.urlopen(url,timeout=60)as r,p.open('wb')as f:
 while b:=r.read(1<<20):f.write(b);h.update(b);s.update(b);n+=len(b)
assert n==72171588 and h.hexdigest()=='05110c26350d384da0315291b13490a1aa4879d8b80af1d1117fd072d46bdff0' and s.hexdigest()=='df831c10695607180de1536298acafd4163b2ad1'
print(json.dumps({'bytes':n,'publishedSha1':s.hexdigest(),'sha256':h.hexdigest(),'url':url},sort_keys=True))
