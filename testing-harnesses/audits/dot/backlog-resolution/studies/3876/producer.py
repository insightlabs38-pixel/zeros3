"""Independent actual Parquet footer and column-chunk range geometry."""
import hashlib,json,pathlib,struct,sys,fastparquet
root=pathlib.Path(__file__).resolve().parents[1];base=pathlib.Path(sys.argv[1])
a=json.loads((root/'3157/out/source.json').read_text());b=json.loads((root/'3188/out/result.json').read_text())
source=[(base/'zs-alp3157'/'alp_extended.zstd.parquet',a['sha256'])]+[(base/'zs-alp-holdout3188'/x['file'],x['sha']) for x in b['sources']]
result=[]
for path,sha in source:
 raw=path.read_bytes();assert hashlib.sha256(raw).hexdigest()==sha and raw[-4:]==b'PAR1'
 footer=struct.unpack('<I',raw[-8:-4])[0];start=len(raw)-footer-8;assert start>=4
 pf=fastparquet.ParquetFile(str(path));groups=pf.row_groups
 def rg(off,n):
  assert 0<=off<=len(raw) and n>0 and off+n<=len(raw)
  return dict(offset=off,length=n,sha=hashlib.sha256(raw[off:off+n]).hexdigest())
 def col(g,c):
  m=groups[g].columns[c].meta_data
  off=min(x for x in [m.data_page_offset,m.dictionary_page_offset] if x is not None and x>0)
  n=m.total_compressed_size;assert off>=4 and off+n<=start
  return rg(off,n)
 qs=[dict(kind='footer',group=-1,columns=[],ranges=[rg(start,footer+8)])]
 for g in sorted({0,len(groups)//2,len(groups)-1}):
  n=len(groups[g].columns);assert n>0
  qs.append(dict(kind='narrow',group=g,columns=[0],ranges=[col(g,0)]))
  if n>1:qs.append(dict(kind='narrow',group=g,columns=[0,n-1],ranges=[col(g,0),col(g,n-1)]))
 g=len(groups)//2;n=len(groups[g].columns)
 qs.append(dict(kind='wide',group=g,columns=list(range(n)),ranges=[col(g,c) for c in range(n)]))
 result.append(dict(file=path.name,sha=sha,bytes=len(raw),rowgroups=len(groups),columns=pf.columns,queries=qs,requested={k:sum(r['length'] for q in qs if q['kind']==k for r in q['ranges']) for k in ('footer','narrow','wide')}))
print(json.dumps(dict(fastparquet=fastparquet.__version__,sources=result),sort_keys=True,separators=(',',':')))
