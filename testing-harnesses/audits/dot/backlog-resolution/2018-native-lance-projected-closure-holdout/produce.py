import pathlib,json,hashlib,tempfile,shutil,sys
import lance,pyarrow as pa
d=pathlib.Path(__file__).parent;sys.path.insert(0,'/tmp/zs-resume/studies/1975');from closure import parse
base=pathlib.Path('/tmp/zs-resume/studies/1975/data');results=[]
def total(p,paths):return sum((p/q).stat().st_size for q in paths)
for name,old,keep in [('classic-v1',6,['size_plus']),('stable-v2',6,['id','size']),('stable-v2',6,['size_plus']),('classic-v1',9,['id']),('stable-v2',10,['id','vec']),('stable-v2',10,['id','size'])]:
 source=base/name;orig=lance.dataset(str(source),version=old);raw=orig.to_table(with_row_id=True);schema=orig.schema.names;oldcl=parse(source,old);oldhash={q:hashlib.sha256((source/q).read_bytes()).hexdigest()for q in oldcl['paths']}
 for keep in [keep]:
  with tempfile.TemporaryDirectory()as tmp:
   case=name+'-v'+str(old)+'-'+','.join(keep).replace(',','-');target=d/'data'/case;target.mkdir();
   for q in oldcl['paths']:
    p=target/q;p.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(source/q,p)
   x=lance.dataset(str(target));x.drop_columns([q for q in schema if q not in keep]);new=x.version;assert new==old+1
   expected=raw.select(keep+['_rowid']);got=x.to_table(with_row_id=True);assert got.equals(expected),(name,keep,got.schema,expected.schema)
   cl=parse(target,new);files={q:hashlib.sha256((target/q).read_bytes()).hexdigest()for q in cl['paths']};reuse=[q for q,v in files.items()if oldhash.get(q)==v]
   # Every data file retained by the new manifest has an identical original physical source file.
   assert all(q in reuse for q in files if q.startswith('data/')),(name,keep)
   dest=pathlib.Path(tmp)/'closed';dest.mkdir()
   for q in cl['paths']:p=dest/q;p.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(target/q,p)
   z=lance.dataset(str(dest),version=new);assert z.to_table(with_row_id=True).equals(expected)
   idx=z.list_indices();assert all(set(i['fields'])<=set(keep) for i in idx),idx
   if 'size'in keep:
    assert z.to_table(columns=['id','size'],filter='size >= 16').equals(orig.to_table(columns=['id','size'],filter='size >= 16'))
   if 'vec'in keep:
    v=raw['vec'][0].as_py();aa=z.to_table(columns=['id'],nearest={'column':'vec','q':v,'k':7});bb=orig.to_table(columns=['id'],nearest={'column':'vec','q':v,'k':7});assert aa.equals(bb),(name,keep,aa,bb)
   result=dict(name=name,case=case,old=old,new=new,keep=keep,rows=got.num_rows,receipt={q:dict(bytes=(target/q).stat().st_size,sha256=files[q])for q in files},old_bytes=total(source,oldcl['paths']),target_bytes=total(target,cl['paths']),reused_bytes=total(target,reuse),old_data=sum(q.startswith('data/')for q in oldcl['paths']),new_data=sum(q.startswith('data/')for q in cl['paths']),indices=[dict(name=i['name'],fields=i['fields'])for i in idx],old_paths=oldcl['paths'],new_paths=cl['paths'],reused_paths=reuse);results.append(result);print({k:v for k,v in result.items()if not k.endswith('paths')},flush=True)
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
