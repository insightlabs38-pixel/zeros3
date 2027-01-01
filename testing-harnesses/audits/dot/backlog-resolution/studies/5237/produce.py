from pathlib import Path
import sys,json,hashlib,zipfile
import tensorstore as ts
import sys
sys.path.insert(0,str(Path('studies/5236').resolve()))
from read import DB,sha
def make(root,source,mode):
 root.mkdir();base={'driver':'file','path':str(root)+'/'}
 spec={'driver':'ocdbt','base':base,'value_data_prefix':'values/','btree_node_data_prefix':'trees/','version_tree_node_data_prefix':'versions/','target_data_file_size':32768,'config':{'manifest_kind':mode,'max_inline_value_bytes':24,'max_decoded_node_bytes':512,'version_tree_arity_log2':1,'compression':{'id':'zstd','level':3}}}
 store=ts.KvStore.open(spec).result();b=ts.KvStore.open(base).result();src=json.load(open('studies/5204/out/source.json'))
 entries=src['files'][::8];want={};snapshots={}
 for step in range(6):
  v=step%3+1;d=source/f'v{v}'
  target={('cut/'+p.name).encode():p.read_bytes() for p in d.iterdir()};target[b'cut/manifest']=(source/f'v{v}.manifest.json').read_bytes()
  target.update({('meta/'+x['path']).encode():bytes.fromhex(x['old_sha' if v==1 else 'new_sha']) for x in entries if not(step==4 and x is entries[0])})
  target.update({b'':b'',b'bin\0key':b'actual binary key',b'bin\xff':bytes([255,0,128]),b'inline':b'hi',b'empty':b''})
  tx=ts.Transaction(atomic=True);t=store.with_transaction(tx)
  for k in set(want)-set(target):t.write(k,None).result()
  for k,value in sorted(target.items()):
   if want.get(k)!=value:t.write(k,value).result()
  tx.commit_async().result();gen=ts.ocdbt.dump(b).result()['versions'][-1]['generation_number'];snapshots[gen]=target;want=target
 db=DB(root);config=db.open();assert config['compression']==1
 res=[]
 for gen,values in snapshots.items():
  oracle=ts.KvStore.open({'driver':'ocdbt','base':base,'version':gen}).result();got=db.snapshot(gen)
  assert dict(got)==values and sorted(oracle.list().result())==sorted(values)
  assert all(oracle[k]==v for k,v in got);h=hashlib.sha256()
  for k,v in got:h.update(len(k).to_bytes(4,'little')+k+len(v).to_bytes(8,'little')+v)
  res.append(dict(gen=gen,rows=len(got),identity=h.hexdigest(),exact=True))
 return dict(mode=mode,config=config,frames=len(db.frames),indirect=len(db.values),snapshots=res)
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);src=Path(sys.argv[2]);receipts=[make(root/m,src,m) for m in ('single','numbered')]
 print(json.dumps(receipts,indent=2,sort_keys=True))
 out=Path('studies/5237/out');files=[]
 with zipfile.ZipFile(out/'actual-compressed-ocdbt.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
  for p in sorted(root.rglob('*')):
   if not p.is_file() or p.name.endswith('.lock'):continue
   name=p.relative_to(root).as_posix();b=p.read_bytes();files.append(dict(path=name,bytes=len(b),sha256=sha(b)))
   i=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-compressed-ocdbt.zip').read_bytes()),files=files),indent=2)+'\n')
if __name__=='__main__':main()
