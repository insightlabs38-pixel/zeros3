"""Actual SQLite Backup API vs logical key changes under deterministic interleaved committed writers."""
import gzip,hashlib,json,os,pathlib,sqlite3,sys,tempfile,time,zlib
source=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
def encode(v):return json.dumps(v,sort_keys=True,separators=(',',':')).encode()
events=[json.loads(l) for l in gzip.open(source,'rt')];assert len(events)==21559
values={e['id']:encode(e) for e in events};assert len(values)==len(events)
keys=sorted(values);initial={k:values[k] for k in keys[:16000]}
def digest(m):
 h=hashlib.sha256(b'ZeroS3 sqlite logical rows reference v1\0')
 for k,v in sorted(m.items()):h.update(bytes.fromhex(k));h.update(len(v).to_bytes(8,'little'));h.update(v)
 return h.hexdigest()
def changes(epoch,state):
 # Sparse and scattered lifecycle; actual value corpus, explicit controlled edits.
 if epoch%3==0:pick=[keys[(epoch*17+i*1543)%16000] for i in range(32)]
 else:pick=keys[epoch*53:epoch*53+32]
 ops=[]
 for i,k in enumerate(pick):
  if i%7==0:ops.append((k,None))
  else:
   v=json.loads(values[k]);v['test_epoch']=epoch;ops.append((k,encode(v)))
 for k in keys[16000+(epoch-1)*24:16000+epoch*24]:ops.append((k,values[k]))
 return ops
def model_apply(state,ops):
 d=state.copy()
 for k,v in ops:
  if v is None:d.pop(k,None)
  else:d[k]=v
 return d
def setup(p,page):
 c=sqlite3.connect(p);c.execute(f'PRAGMA page_size={page}');assert c.execute('PRAGMA journal_mode=WAL').fetchone()[0]=='wal'
 c.execute('PRAGMA wal_autocheckpoint=0');c.execute('CREATE TABLE rows (k TEXT PRIMARY KEY,v BLOB NOT NULL,category TEXT NOT NULL) WITHOUT ROWID');c.execute('CREATE INDEX category ON rows(category,k)');c.execute('CREATE TABLE epoch(n INTEGER)');c.execute('INSERT INTO epoch VALUES (0)')
 c.executemany('INSERT INTO rows VALUES (?,?,?)',[(k,v,json.loads(v)['project']) for k,v in initial.items()]);c.commit();c.execute('PRAGMA wal_checkpoint(TRUNCATE)');return c
def update(c,epoch,ops):
 with c:
  for k,v in ops:
   if v is None:c.execute('DELETE FROM rows WHERE k=?',(k,))
   else:c.execute('INSERT INTO rows VALUES (?,?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v,category=excluded.category',(k,v,json.loads(v)['project']))
  c.execute('UPDATE epoch SET n=?',(epoch,))
def check(p,models):
 c=sqlite3.connect(p);assert c.execute('PRAGMA integrity_check').fetchone()[0]=='ok'
 ep=c.execute('SELECT n FROM epoch').fetchone()[0];m=dict(c.execute('SELECT k,v FROM rows'));assert m==models[ep];c.close();return ep,m
def delta(prev,next,page):
 blocks=lambda b:[b[i:i+page] for i in range(0,len(b),page)]
 a,b=blocks(prev),blocks(next);diff=[(i,x) for i,x in enumerate(b) if i>=len(a) or x!=a[i]]
 wire=b''.join(i.to_bytes(8,'little')+x for i,x in diff)
 restored=list(a[:len(b)])+[b'']*max(0,len(b)-len(a))
 for i,x in diff:restored[i]=x
 assert b''.join(restored)==next
 return len(diff),len(wire),len(zlib.compress(wire,3))
def logical(prev,next):
 ops=[(k,next.get(k)) for k in sorted(set(prev)|set(next)) if prev.get(k)!=next.get(k)]
 raw=b''.join(bytes.fromhex(k)+(len(v).to_bytes(8,'little')+v if v is not None else b'\xff'*8) for k,v in ops)
 assert model_apply(prev,ops)==next
 return len(ops),len(raw),len(zlib.compress(raw,3))
with tempfile.TemporaryDirectory(prefix='zs-sqlite5003-') as tmp:
 d=pathlib.Path(tmp)
 for page in (4096,16384):
  for pin in (False,True):
   p=d/'source.sqlite';w=setup(p,page);r=sqlite3.connect(p);models={0:initial};epoch=0;prev=None;prev_model=None
   def backup(label,interleaved):
    global epoch,prev,prev_model
    f=d/(label+'.sqlite');dest=sqlite3.connect(f);steps=[];start=time.perf_counter_ns()
    if pin:r.execute('BEGIN');cut=r.execute('SELECT n FROM epoch').fetchone()[0]
    else:cut=epoch
    def progress(status,remaining,total):
     global epoch
     steps.append((status,remaining,total))
     if interleaved and epoch<8:
      epoch+=1;ops=changes(epoch,models[epoch-1]);update(w,epoch,ops);models[epoch]=model_apply(models[epoch-1],ops)
    r.backup(dest,pages=16,progress=progress,sleep=0.001)
    if pin:r.rollback()
    dest.close();elapsed=time.perf_counter_ns()-start
    ep,m=check(f,models)
    assert ep==cut if pin else cut<=ep<=epoch
    body=f.read_bytes();assert len(body)%page==0
    receipt=dict(page=page,pinned=pin,label=label,epoch=ep,start_epoch=cut,end_epoch=epoch,rows=len(m),rowSHA=digest(m),fileSHA=sha(body),physical_bytes=len(body),callback_steps=len(steps),restart_signals=sum(b[1]>a[1] for a,b in zip(steps,steps[1:])),elapsed_ns=elapsed,integrity=True)
    if prev is not None:
     receipt.update(zip(('changed_pages','page_recipe_raw','page_recipe_zlib'),delta(prev,body,page)))
     receipt.update(zip(('changed_records','logical_recipe_raw','logical_recipe_zlib'),logical(prev_model,m)))
    print(json.dumps(receipt,sort_keys=True),flush=True)
    # Preserve native follow-up inputs, not full private transient databases.
    if page==4096 and pin:
     ops=sorted(m.items()) if prev_model is None else [(k,m.get(k)) for k in sorted(set(m)|set(prev_model)) if m.get(k)!=prev_model.get(k)]
     wire=b''.join(encode(dict(key=k,value=v.decode() if v is not None else None))+b'\n' for k,v in ops)
     (out/(label+'.jsonl.gz')).write_bytes(gzip.compress(wire,mtime=0))
    prev,prev_model=body,m;f.unlink()
   backup('base',False);backup('interleaved',True);backup('settled',False)
   for _ in range(3):
    epoch+=1;ops=changes(epoch,models[epoch-1]);update(w,epoch,ops);models[epoch]=model_apply(models[epoch-1],ops);backup('epoch'+str(epoch),False)
   r.close();w.close()
   for q in d.glob('source.sqlite*'):q.unlink()
