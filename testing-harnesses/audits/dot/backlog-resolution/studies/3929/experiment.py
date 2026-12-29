"""External content-defined row groups for content-defined Parquet pages."""
import pathlib,sys,hashlib,struct,json,collections
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3912'))
from experiment import variants,tables,parse,sha,pq,pa
def bounds(lines):
 out=[0];h=0;last=0
 for i,line in enumerate(lines,1):
  k=int.from_bytes(hashlib.sha256(line.encode()).digest()[:8],'little')
  h=((h<<1)+k)&((1<<64)-1)
  n=i-last
  if n>=12288 or (n>=4096 and (h&4095)==0):
   out.append(i);last=i;h=0
 if out[-1]!=len(lines):out.append(len(lines))
 return out
def group_hash(rows):
 h=hashlib.sha256()
 for x in rows:
  b=x.encode();h.update(struct.pack('<I',len(b)));h.update(b)
 return h.hexdigest()
def run(directory):
 prior=json.load(open('/tmp/zs-resume/studies/3912/out/result.json'))
 out=[];rec=[]
 geometries={}
 for version,rows in variants.items():
  b=bounds(rows)
  geometries[version]=[(a,z,group_hash(rows[a:z]))for a,z in zip(b,b[1:])]
 base=set(x[2]for x in geometries['base'])
 for dictionary in (False,['token']):
  for mode,cdc in [('fixed',False),('cdc0',{'min_chunk_size':16384,'max_chunk_size':65536,'norm_level':0}),('cdc2',{'min_chunk_size':16384,'max_chunk_size':65536,'norm_level':2})]:
   copies={}
   for var,t in tables.items():
    path=directory/f"rowcdc-{'dict' if dictionary else 'plain'}-{mode}-{var}.parquet"
    with pq.ParquetWriter(path,t.schema,use_dictionary=dictionary,compression='snappy',data_page_version='2.0',data_page_size=32768,write_batch_size=128,write_page_index=True,use_content_defined_chunking=cdc)as writer:
     for a,z,_ in geometries[var]:writer.write_table(t.slice(a,z-a),row_group_size=z-a)
    pf=pq.ParquetFile(path);assert pf.read().equals(t) and pf.metadata.num_row_groups==len(geometries[var])
    for i,(a,z,_)in enumerate(geometries[var]):assert pf.metadata.row_group(i).num_rows==z-a
    f=parse(path);copies[var]=f;rec.append(dict(dictionary=bool(dictionary),mode=mode,version=var,**f))
   b=copies['base'];bp={p['sha']:p['length']for p in b['pages']};summary={}
   for var,f in copies.items():
    pb=sum(p['length']for p in f['pages']);reuse=sum(p['length']for p in f['pages']if p['sha']in bp)
    g=geometries[var];total=sum(z-a for a,z,_ in g);rowsShared=sum(z-a for a,z,h in g if h in base)
    summary[var]=dict(file_bytes=f['bytes'],page_bytes=pb,page_wire_reuse=reuse,groups=len(g),group_rows=total,exact_group_shared_rows=rowsShared)
   uniq={p['sha']:p['length']for f in copies.values()for p in f['pages']};union=sum(uniq.values())+sum(v['file_bytes']-v['page_bytes']for v in summary.values())
   priorarms=[dict(group=x['group'],union=x['unique_page_wire']+x['metadata_other'],file_bytes=x['all_file_bytes'])for x in prior['layouts']if x['dictionary']==bool(dictionary)and x['mode']==mode]
   out.append(dict(mode=mode,dictionary=bool(dictionary),all_file_bytes=sum(v['file_bytes']for v in summary.values()),unique_wire_and_metadata=union,summary=summary,prior=priorarms))
 return dict(geometries=geometries,comparisons=out,files=rec)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
