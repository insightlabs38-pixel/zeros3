import pathlib,sys,urllib.request,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
rev='0ce6f9fce842e6108b759b88b48efdf25ca43af4'
for path,name,expected in [
 ('index.vcf','index.vcf','d99c0251010dae47b019b85bb732865fb910cb680e7b43ea3a4b49fcf8216304'),
 ('longrefs/index.vcf','longrefs.vcf','b66b5b464f40fae023ab4b27a49184c54b68c04fe2f2f83f7fc0dd37a3866f2f')]:
 p=root/name
 if not p.exists():
  with urllib.request.urlopen('https://raw.githubusercontent.com/samtools/htslib/'+rev+'/test/'+path,timeout=30) as r:b=r.read(2<<20);assert not r.read(1)
  assert hashlib.sha256(b).hexdigest()==expected;p.write_bytes(b)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==expected
