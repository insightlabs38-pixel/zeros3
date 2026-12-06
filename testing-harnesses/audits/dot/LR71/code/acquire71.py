"""Small nonexecuted official NuGet holdout, including ReadyToRun distributions."""
import csv, hashlib, io
from pathlib import Path
import sys, urllib.request, zipfile
p=Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("package","version","url","member","local","bytes","package_sha256","sha256","state"))
def sha(b):return hashlib.sha256(b).hexdigest()
for package,versions,members in (
 ("Microsoft.NETCore.App.Runtime.linux-x64",("9.0.4","10.0.3","10.0.4"),[
   (f"runtimes/linux-x64/lib/net{{major}}.0/{f}.dll",f+"-R2R",".dll")
   for f in ("System.Private.CoreLib","System.Linq","System.Net.Http")]),
 ("FSharp.Core",("8.0.403","9.0.300","10.0.100"),[("lib/netstandard2.0/FSharp.Core.dll","FSharp.Core",".dll")]),
 ("ILRepack",("2.0.38","2.0.40","2.0.43"),[("tools/ILRepack.exe","ILRepack",".dll")]),
):
 for ver in versions:
  key=package.lower();url=f"https://api.nuget.org/v3-flatcontainer/{key}/{ver}/{key}.{ver}.nupkg"
  try:
   with urllib.request.urlopen(url,timeout=30) as r:
    data=r.read((96<<20)+1)
   if len(data)>96<<20:raise ValueError("archive bound")
   with zipfile.ZipFile(io.BytesIO(data)) as z:
    for member,f,suffix in members:
     member=member.format(major=ver.split(".")[0]);local=f+"-"+ver+suffix
     try:
      inf=z.getinfo(member)
      if inf.file_size>32<<20:raise ValueError("DLL bound")
      content=z.read(inf)
      if not content.startswith(b"MZ"):raise ValueError("not a PE image")
      (p/local).write_bytes(content)
      w.writerow((package,ver,url,member,local,len(content),sha(data),sha(content),"official"))
     except (KeyError,ValueError) as e:
      w.writerow((package,ver,url,member,local,0,sha(data),"",type(e).__name__))
  except (OSError,ValueError,zipfile.BadZipFile) as e:
   w.writerow((package,ver,url,"","",0,"","",type(e).__name__))
  sys.stdout.flush()
