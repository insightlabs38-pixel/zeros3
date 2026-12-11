from pathlib import Path
import tarfile
import hashlib
r=Path(__file__).resolve().parent
d=r/"tmp"
files=("git-2.51.3.tar.xz","ffmpeg-7.1.6.tar.xz")
for fn in files:
 p=r.parent/"ma1510"/"corpus"/fn
 assert p.is_file()
 with p.open("rb") as f: print("corpus",fn,hashlib.file_digest(f,"sha256").hexdigest())
 with tarfile.open(p,"r:xz") as t:
  for ext in ((".c",".h"),(".md",".txt",".texi",".adoc")):
   names=sorted((m.name,m) for m in t if m.isfile() and m.name.lower().endswith(ext) and m.size>=16*1024)
   chosen=names[len(names)//2][1]
   with t.extractfile(chosen) as f: buf=f.read(65536)
   name=fn.split("-")[0]+("-code" if ext[0]==".c" else "-docs")
   (d/name).write_bytes(buf)
   print(name,chosen.name,len(buf),hashlib.sha256(buf).hexdigest())
