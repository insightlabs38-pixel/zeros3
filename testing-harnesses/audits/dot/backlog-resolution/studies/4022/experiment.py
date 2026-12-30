import pathlib,sys,json,struct,importlib.util
import pyarrow as pa,pyarrow.orc as orc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('mixed4011',base/'4011/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);m=x.m
# Actual source-derived file inventory, plus controlled null/long-string/overflow boundaries.
def main(root):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);t,manifest=x.a.table();n=len(t);rows=t.to_pylist();src=x.a.root
 def make(lo,hi,cohort):
  r=rows[lo:hi];first=lo==0
  texts=[(src/a['path']).read_bytes()[:4096].decode('utf-8','replace')for a in r]
  if cohort=='null-heavy':
   sizes=[None if first or i%7==0 else a['size']for i,a in enumerate(r)]
   strs=[None if first or i%11==0 else a['path']for i,a in enumerate(r)]
   big=[None if first else a['sha'] for a in r]
   tf=[None if first else a['size']/1000 for a in r]
   nested=[None if first else ([None,a['size'],None] if i%3 else [])for i,a in enumerate(r)]
  else:
   sizes=[(1<<62)+a['size'] if i%2==0 else a['size']for i,a in enumerate(r)]
   strs=texts;big=[a['sha']for a in r];tf=[a['size']/1000 for a in r]
   nested=[[a['size'],len(a['path']),None,a['stats']['lines']]for a in r]
  return pa.table({'size':pa.array(sizes,pa.int64()),'text':pa.array(strs,pa.string()),'sha':pa.array(big,pa.binary()),'flag':pa.array([None if first and cohort=='null-heavy' else a['test']for a in r],pa.bool_()),'f':pa.array(tf,pa.float64()),'items':pa.array(nested,pa.list_(pa.int64()))})
 def summarize(raw):
  v=m.m.fields(raw);kinds=sorted(set(v)-{1,10});out={'count':m.m.one(v,1,None),'null':m.m.one(v,10,None),'kinds':kinds}
  for k in kinds:
   f=m.m.fields(m.m.one(v,k));out[str(k)]={'ids':sorted(f),'bytes':len(m.m.one(v,k))}
   if k==2:out[str(k)]['sum']=m.m.one(f,3,None)
   if k==4:out[str(k)]['boundsLengths']=[len(m.m.one(f,i,b''))for i in (1,2,4,5)]
  return out
 observations=[]
 for cohort in ('null-heavy','long-overflow'):
  a,b=make(0,n//2,cohort),make(n//2,n,cohort);tables=[a,b,pa.concat_tables([a,b])]
  for codec in ('uncompressed','zstd'):
   stats=[];hashes=[]
   for i,table in enumerate(tables):
    path=root/f'{cohort}-{codec}-{i}.orc';orc.write_table(table,path,stripe_size=131072,compression=codec,batch_size=512,row_index_stride=1024)
    obj=path.read_bytes();reader=orc.ORCFile(path);assert reader.read().equals(table)
    with path.open('rb')as fd:assert len(pyorc.Reader(fd))==len(table)
    f=m.tail(obj)['fields'];stats.append([summarize(q)for q in f[7]]);hashes.append(m.m.sha(obj))
   for a,b,c in zip(*stats):
    assert a['count']+b['count']==c['count'] and bool(a['null'] or b['null'])==bool(c['null'])
   observations.append({'cohort':cohort,'codec':codec,'rows':n,'sourceSHA':hashes,'stats':stats})
 print(json.dumps({'manifest':manifest,'cases':observations},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
