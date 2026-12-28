import pathlib,sys,json,hashlib,pyarrow as pa
base=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);eos=b'\xff'*4+b'\0'*4;results=[]
for n in ['3210','3211']:
 m=json.load(open('studies/'+n+'/out/result.json'))
 for x in m['sources']:
  b=(base/('zs-ipc'+n)/x['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==x['sha'];batches=list(pa.ipc.open_stream(b));messages=x['messages'];rec=[j for j,z in enumerate(messages) if z['type']=='record batch'];assert len(rec)==len(batches);nrec=len(rec);cases=[[],[0],[nrec//2],[nrec-1],list(range(1,min(nrec,4))),sorted({0,nrec//2,nrec-1})]
  if nrec>10:cases += [list(range(nrec//3,2*nrec//3)),list(range(0,nrec,17))]
  for ci,want in enumerate(cases):
   chosen=set(want);last=rec[want[-1]] if want else -1;first=rec[want[0]] if want else -1;full=[];active=[];chains={};count=0
   for j,z in enumerate(messages):
    if z['type']=='schema':continue
    if j>last:break
    if z['type']=='dictionary':
     full.append(j)
     if j<first:
      if not z['delta']:chains[z['id']]=[j]
      else:chains[z['id']].append(j)
     else:active.append(j)
    elif z['type']=='record batch':
     if count in chosen:full.append(j);active.append(j)
     count+=1
   minimal=sorted([j for c in chains.values() for j in c]+active)
   def assemble(ids):return b[:x['schema_end']]+b''.join(b[messages[j]['start']:messages[j]['end']] for j in ids)+eos
   expected=[row for i in want for row in batches[i].to_pylist()];a=assemble(full);q=assemble(minimal)
   assert pa.ipc.open_stream(a).read_all().to_pylist()==expected
   assert pa.ipc.open_stream(q).read_all().to_pylist()==expected
   f=f'{n}-{x["file"]}-{ci}.arrows';(root/f).write_bytes(a)
   results.append(dict(source_group=n,source=x['file'],source_sha=x['sha'],case=ci,selected=want,rows=len(expected),file=f,wire_sha=hashlib.sha256(a).hexdigest(),wire_bytes=len(a),all_dictionary_history_messages=len(full),minimal_messages=len(minimal),minimal_bytes=len(q),minimal_sha=hashlib.sha256(q).hexdigest(),source_bytes=len(b)))
print(json.dumps(results,indent=2))
