import base64,hashlib,json,pathlib,sys,urllib.request
p=pathlib.Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
fixtures=[
 ('samtools/samtools','quickcheck30','5285f20284ceeae215d60b2203b369ca49c0df83'),
 ('samtools/samtools','quickcheck30-truncated','eddece89e8b94d59822e34999d1ea5cb0da95cbe'),
 ('samtools/samtools','mpileup1','a09ba4d9eef056f46081dbd5f9c9f729c069d9f0'),
 ('samtools/htslib','range','5be551c4772b0a770cc5b9371b25e0f3c7b335fc'),
 ('samtools/htslib','largeaux-java','ceafd2fd28c9c06b2ae3d4c1d7e23dc30715a275')]
for repo,name,sha in fixtures:
 with urllib.request.urlopen('https://api.github.com/repos/'+repo+'/git/blobs/'+sha,timeout=20) as f:r=json.load(f)
 b=base64.b64decode(r['content']);assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==sha
 p.joinpath(name+'.cram').write_bytes(b);print(repo,name,sha,len(b),hashlib.sha256(b).hexdigest(),list(b[4:6]),flush=True)
