import base64,hashlib,json,pathlib,sys,urllib.request
p=pathlib.Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
fixtures=[
 ('samtools/samtools','bedcov','1d10a6f742770765405e76565ff38f4da088f8f8','16421aebee25e9f7e03bd0c8cd0f9403a8d91227'),
 ('samtools/samtools','ce5b','a2eb5c563853f08db36abec2c552d5697a54ca2c','cf06067964027677f96ef804fd29d048352fd863'),
 ('samtools/samtools','mpileup1','592bda410be0b63d0c199c0ac8825b493245102a','5b2c7d0e5b74d2a069bd8c85de2e1ec246caae5e'),
 ('samtools/samtools','11target','e6f01d586b5bb6fa2d8429480fb303c401a66681','ac059f67500989aa948b4e5cbd8214ca102d9ca2'),
 ('samtools/htslib','colons','53b60313074e247143592d15c7282375894ee314','71dbd1a8959fbaca13aa8fe0624624d4c87ef80d'),
 ('samtools/htslib','range','5cb42709613cef79ed180dae3da792ce86763c28','b0b74323480bb6fb3a79e861d1e2eae9b4ba52cf')]
for repo,name,bam,bai in fixtures:
 for ext,sha in (('.bam',bam),('.bam.bai',bai)):
  with urllib.request.urlopen('https://api.github.com/repos/'+repo+'/git/blobs/'+sha,timeout=20) as f:r=json.load(f)
  b=base64.b64decode(r['content'])
  assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==sha
  p.joinpath(name+ext).write_bytes(b)
  print(repo,name+ext,sha,len(b),hashlib.sha256(b).hexdigest(),flush=True)
