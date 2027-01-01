"""Reconstruct pinned public reference-sequence inputs, preserving volatile annotations from checked-in receipts."""
import hashlib,pathlib,sys,urllib.request,shutil
study=pathlib.Path(__file__).resolve().parent
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
pins={pathlib.Path(l.split()[1]).name:l.split()[0] for l in (study/'out/inputs.sha256').read_text().splitlines()}
urls={}
for a,n in [('hg19','chrM'),('hg38','chrM'),('mm10','chrM'),('hg38','chrUn_KI270317v1')]:
 urls[a+'_'+n+'.fa.gz']=f'https://hgdownload.soe.ucsc.edu/goldenPath/{a}/chromosomes/{n}.fa.gz'
for acc in ['NC_012920.1','NC_005089.1']:
 urls[acc+'.fa']=f'https://eutils.ncbi.nlm.nih.gov/entrez/eutils/efetch.fcgi?db=nuccore&id={acc}&rettype=fasta&retmode=text'
for sp in ['human','mouse']:
 urls['ensembl_'+sp+'_MT.txt']=f'https://rest.ensembl.org/sequence/region/{sp}/MT?content-type=text/plain'
for name,expected in pins.items():
 p=root/name
 if not p.exists():
  local=study/'out/source-annotations'/name
  if local.exists():shutil.copyfile(local,p)
  else:
   with urllib.request.urlopen(urllib.request.Request(urls[name],headers={'Content-Type':'text/plain'}),timeout=60) as r:
    b=r.read(1<<20);assert not r.read(1)
   assert hashlib.sha256(b).hexdigest()==expected,(name,'wire source changed')
   p.write_bytes(b)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==expected,(name,'pinned bytes changed')
