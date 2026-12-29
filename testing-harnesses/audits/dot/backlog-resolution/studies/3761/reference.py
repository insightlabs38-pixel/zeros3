"""Actual WAL format-derived groups: no syscall trace or acknowledgement deferral."""
import pathlib,sys,struct,json,hashlib
from collections import defaultdict
root=pathlib.Path(sys.argv[1]);manifest=json.load(open('/tmp/zs-resume/studies/3747/out/producer.json'))
def sha(x):return hashlib.sha256(x).hexdigest()
def checksum(data,endian,prev=(0,0)):
 assert len(data)%8==0
 s0,s1=prev
 for x,y in struct.iter_unpack(endian+'II',data):s0=(s0+x+s1)&0xffffffff;s1=(s1+y+s0)&0xffffffff
 return s0,s1
def parse(w):
 magic,ver,bs,seq,s1,s2,a,b=struct.unpack_from('>8I',w);assert magic in (0x377f0682,0x377f0683)and ver==3007000 and bs==4096
 en='<'if magic==0x377f0682 else '>';c=checksum(w[:24],en);assert c==(a,b)
 assert (len(w)-32)%(24+bs)==0
 frames=[]
 for at in range(32,len(w),bs+24):
  pn,db,salt1,salt2,x,y=struct.unpack_from('>6I',w,at);p=w[at+24:at+24+bs]
  assert pn>0 and (salt1,salt2)==(s1,s2);c=checksum(w[at:at+8]+p,en,c);assert c==(x,y)
  frames.append(dict(page=pn,commit=db,data=p,offset=at))
 assert frames and frames[-1]['commit']>0
 return frames
def coverage(intervals,block,oldlen):
 chunks=defaultdict(list);first={}
 for lo,hi in intervals:
  assert hi>lo
  for i in range(lo//block,(hi-1)//block+1):
   a,b=max(lo,i*block)-i*block,min(hi,(i+1)*block)-i*block
   if i not in first:first[i]=(a,b)
   chunks[i].append((a,b))
 result=dict(block=block,writes=len(intervals),dirty_blocks=len(chunks),partial_first=0,existing_partial_first=0,entire_old_covered_after=0,existing_source_blocks_saved=0,known_empty_first=0)
 for i,v in chunks.items():
  old=max(0,min(block,oldlen-i*block));a,b=first[i]
  if a==0 and b==block:continue
  result['partial_first']+=1
  if old<=0:result['known_empty_first']+=1;continue
  result['existing_partial_first']+=1
  end=0
  for l,h in sorted(v):
   if l>end:break
   end=max(end,h)
  if end>=old:result['entire_old_covered_after']+=1
  # Source read can be skipped only if all pre-existing bytes are overwritten
  # by submitted batch, not merely from a future write past a commit barrier.
  if end>=old:result['existing_source_blocks_saved']+=1
 return result
def ckpt(db,frames):
 result=bytearray(db);size=frames[-1]['commit']*4096;result.extend(b'\0'*max(0,size-len(result)))
 latest={}
 for f in frames:latest[f['page']]=f['data']
 for page,p in latest.items():
  start=(page-1)*4096
  if start<size:result[start:start+4096]=p
 return bytes(result[:size]),latest
rows=[];files={};operations=[]
for stage in manifest['stages']:
 w=(root/stage['stage']/'db.sqlite-wal').read_bytes();db=(root/stage['stage']/'db.sqlite').read_bytes()
 for f in stage['files']:
  actual=w if f['name'].endswith('-wal')else db;assert len(actual)==f['size'] and sha(actual)==f['sha']
 frames=parse(w);files[stage['stage']]=(db,w,frames)
 cuts=[];prev=32
 for f in frames:
  if f['commit']:
   end=f['offset']+4120;cuts.append((prev,end));prev=end
 parent=stage['parent'];prior=files.get(parent);append=bool(prior and w.startswith(prior[1]));start=len(prior[1])if append else 0
 intervals=[];oldlen=start
 # Reset/new WAL has no old live bytes. Existing underlying disk reuse is not claimed.
 if not append:intervals.append((0,32))
 for f in frames:
  off=f['offset']
  if off>=start:intervals.extend([(off,off+24),(off+24,off+4120)])
 if append:assert start in [f['offset']for f in frames] or start==len(w)
 out=dict(stage=stage['stage'],parent=parent,frames=len(frames),commits=len(cuts),append_same_prefix=append,appended_frames=sum(f['offset']>=start for f in frames),wal_bytes=len(w),wal_sha=sha(w),db_bytes=len(db),partial=[coverage(intervals,bs,oldlen)for bs in (4096,16384,65536)])
 # Separate every actual commit cut for the stricter same-barrier accounting.
 epochs=[];left=start
 for _,end in cuts:
  if end<=start:continue
  group=[(a,b)for a,b in intervals if a>=left and b<=end]
  epochs.append(dict(start=left,end=end,profiles=[coverage(group,bs,left)for bs in (4096,16384,65536)]));left=end
 out['wal_commit_epochs']=epochs
 if parent and stage['stage'].endswith('-checkpoint'):
  before,oldwal,oldframes=prior;actual,latest=ckpt(before,oldframes)
  identical=actual==db
  # Exact comparison remains evidence even if page1 header differs.
  differences=[i for i in range(min(len(actual),len(db)))if actual[i]!=db[i]]
  operations.append(dict(source=parent,target=stage['stage'],source_sha=sha(before),target_sha=sha(db),source_size=len(before),target_size=len(db),pages=[i for i in sorted(latest)if i*4096<=len(db)]))
  out['checkpoint']=dict(expected_sha=sha(actual),actual_sha=sha(db),exact=identical,different_bytes=len(differences),first_differences=differences[:16],unique_pages=len(latest),profiles=[coverage([((i-1)*4096,i*4096)for i in sorted(latest)if i*4096<=len(db)],bs,len(before))for bs in (4096,16384,65536)])
 rows.append(out)
if len(sys.argv)>2:pathlib.Path(sys.argv[2]).write_text(json.dumps(operations,sort_keys=True,indent=2)+'\n')
print(json.dumps(rows,sort_keys=True,indent=2))
