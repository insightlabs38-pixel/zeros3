from pathlib import Path
import sys,json,hashlib,base64
import tensorstore as ts
sys.path.insert(0,str(Path('studies/5236').resolve()))
from read import DB
def sh(b):return hashlib.sha256(b).hexdigest()
def main():
 out=[]
 for label,root in [('uncompressed',Path(sys.argv[1])),('compressed',Path(sys.argv[2]))]:
  for mode in ('single','numbered'):
   p=root/mode;db=DB(p);db.open();base={'driver':'file','path':str(p)+'/'}
   for g in sorted(db.version):
    rows=db.snapshot(g);s=ts.KvStore.open({'driver':'ocdbt','base':base,'version':g}).result()
    assert sorted(s.list().result())==[k for k,v in rows] and all(s[k]==v for k,v in rows)
    out.append(dict(label=label,mode=mode,generation=g,rows=[dict(key_b64=base64.b64encode(k).decode(),size=len(v),sha256=sh(v))for k,v in rows]))
 for r in out:print(json.dumps(r,separators=(',',':'),sort_keys=True))
if __name__=='__main__':main()
