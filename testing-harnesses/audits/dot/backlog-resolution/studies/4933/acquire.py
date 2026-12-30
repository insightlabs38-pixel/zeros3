import pathlib,sys,hashlib,urllib.request
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
for name,sha in [('kos','6439c39f2fccb4876563e4b4c9628974d8ccbeada43d661292a5024911389e30'),('nips','d45f9f7ceeadf118117e14346f018273007b765593a4dbe02915d37a1faa58b7')]:
 p=root/(name+'.gz')
 if not p.exists():
  url='https://archive.ics.uci.edu/ml/machine-learning-databases/bag-of-words/docword.'+name+'.txt.gz'
  with urllib.request.urlopen(url,timeout=60) as r:b=r.read(16*1024*1024+1)
  assert len(b)<=16*1024*1024 and hashlib.sha256(b).hexdigest()==sha
  p.write_bytes(b)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==sha
