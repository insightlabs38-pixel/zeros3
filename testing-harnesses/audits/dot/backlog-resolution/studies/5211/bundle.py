from pathlib import Path,PurePosixPath
import hashlib,json,zipfile,sys
root=Path(sys.argv[1])/'typed_v3';out=Path(sys.argv[2])
files=sorted(p for p in root.rglob('*') if p.is_file())
records=[]
with zipfile.ZipFile(out/'java-producer.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
 for p in files:
  rel=str(p.relative_to(root));b=p.read_bytes();records.append(dict(path=rel,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
  i=zipfile.ZipInfo(rel,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
(out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=hashlib.sha256((out/'java-producer.zip').read_bytes()).hexdigest(),files=records),indent=2)+'\n')
print(len(records),hashlib.sha256((out/'java-producer.zip').read_bytes()).hexdigest())
