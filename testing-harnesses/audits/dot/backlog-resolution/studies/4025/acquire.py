import pathlib,sys,hashlib,json,urllib.request
p=pathlib.Path(sys.argv[1]);url='https://repo.maven.apache.org/maven2/org/apache/orc/orc-tools/2.1.3/orc-tools-2.1.3-uber.jar';h=hashlib.sha256();s=hashlib.sha1();n=0
with urllib.request.urlopen(url,timeout=60)as r,p.open('wb')as f:
 while b:=r.read(1<<20):f.write(b);h.update(b);s.update(b);n+=len(b)
assert n==69172236 and h.hexdigest()=='3632062a776c261f9c7a523cd9134b1526afdd4c4687ffec5b0ac52f62209c1b' and s.hexdigest()=='d5bfb1751278ed5ee46cea7953a43281db45b3c0'
print(json.dumps({'bytes':n,'publishedSha1':s.hexdigest(),'sha256':h.hexdigest(),'url':url},sort_keys=True))
