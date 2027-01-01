from pathlib import Path
import tempfile,os,hashlib,struct,json,zipfile
from model import trainer
def frame(p,v,data):
 return struct.pack('<4sIIQ',b'ZCP1',p,v,len(data))+hashlib.sha256(data).digest()+data
def check(raw,p,v):
 if len(raw)<52:raise ValueError('truncated header')
 magic,q,w,n=struct.unpack('<4sIIQ',raw[:20])
 b=raw[52:]
 if magic!=b'ZCP1' or p!=q or v!=w or n!=len(b) or hashlib.sha256(b).digest()!=raw[20:52]:raise ValueError('not exact partition')
 return b
def publish(root,name,raw):
 p=root/(name+'.stage');target=root/name
 with p.open('wb') as f:f.write(raw);f.flush();os.fsync(f.fileno())
 os.replace(p,target);fd=os.open(root,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(fd)
 finally:os.close(fd)
def recover(root):
 for v in (3,2,1):
  try:parts=[check((root/f'p{p}-v{v}').read_bytes(),p,v) for p in (0,1)]
  except (FileNotFoundError,ValueError):continue
  return v,parts
 return None,None
def main():
 actual,meta,replay=trainer();out=Path('studies/5229/out')
 records=[]
 with zipfile.ZipFile(out/'actual-checkpoints.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
  for v,parts in actual.items():
   for p,b in enumerate(parts):
    n=f'p{p}-v{v}';raw=frame(p,v,b);i=zipfile.ZipInfo(n,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,raw);records.append(dict(file=n,bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest()))
 cuts=0;negative=0
 # Genuine local file writes on selected mounted scratch, not a simulated
 # guarantee of disk survival under uncontrolled power loss.
 with tempfile.TemporaryDirectory(prefix='checkpoint5229-',dir=out) as tmp:
  root=Path(tmp)
  for p,b in enumerate(actual[1]):publish(root,f'p{p}-v1',frame(p,1,b))
  for v in (2,3):
   p=0;raw=frame(p,v,actual[v][p]);publish(root,f'p{p}-v{v}',raw)
   selected,parts=recover(root);assert selected==v-1;replay(selected,parts);cuts+=1
   p=1;raw=frame(p,v,actual[v][p])
   for n in (0,4,19,20,51,52,53,len(raw)//2,len(raw)-1):
    publish(root,f'p{p}-v{v}',raw[:n]);selected,parts=recover(root);assert selected==v-1;replay(selected,parts);cuts+=1
   other=bytearray(raw);other[-1]^=1;publish(root,f'p{p}-v{v}',other);selected,parts=recover(root);assert selected==v-1;replay(selected,parts);cuts+=1
   publish(root,f'p{p}-v{v}',raw);selected,parts=recover(root);assert selected==v and tuple(parts)==actual[v];replay(v,parts);cuts+=1
   # Mixed actual partitions are rejected by trainer byte identity even if
   # a naive per-partition latest reader considered both individually valid.
   try:replay(v,[actual[v][0],actual[v-1][1]])
   except (ValueError,AssertionError):negative+=1
   else:raise AssertionError('mixed training state accepted')
   try:check(frame(0,v-1,actual[v-1][0]),0,v)
   except ValueError:negative+=1
   else:raise AssertionError('wrong version accepted')
 (out/'actual-checkpoint-manifest.json').write_text(json.dumps(dict(files=records,zip_sha256=hashlib.sha256((out/'actual-checkpoints.zip').read_bytes()).hexdigest()),indent=2)+'\n')
 print(json.dumps(dict(actual_disk_cut_checks=cuts,actual_mixed_or_wrong_version_refusals=negative,actual_checkpoint_frames=len(records),archive_sha256=hashlib.sha256((out/'actual-checkpoints.zip').read_bytes()).hexdigest(),scope='local fsynced file assembly and truncation/corruption tests, not power-loss guarantee'),indent=2))
if __name__=='__main__':main()
