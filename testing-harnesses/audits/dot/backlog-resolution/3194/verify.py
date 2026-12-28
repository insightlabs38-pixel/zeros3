import zlib,pathlib,sys,json,struct,hashlib,numpy as np,zstandard,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);rows=json.load(open('studies/3193/out/result.json'))['sources'];s=pathlib.Path('studies/3158/alp-golden-oracle.py').read_text();exec(s[s.index('def levels('):s.index('p=pathlib.Path(sys.argv[1])')]);exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0]);zd=zstandard.ZstdDecompressor();receipts=[]
for x in rows:
 path=root/x['file'];b=path.read_bytes();assert sha(b)==x['sha'];foot=struct.unpack('<I',b[-8:-4])[0];r=Compact(b[-8-foot:-8]);m=r.val(12);assert r.i==foot and len(m[4])==len(x['groups']) and m[3]==x['rows'];f=pq.ParquetFile(path);assert f.metadata.num_rows==x['rows']
 pages=values=alp_pages=plain_pages=0;vectors=[]
 for gi,g in enumerate(x['groups']):
  rg=m[4][gi];assert rg[3]==g['rows']
  for c in g['columns']:
   ci=c['column'];md=rg[1][ci][3];a=md[9];end=a+md[7];assert a==c['pages'][0]['offset'] and end==c['pages'][-1]['end'];expected=bytearray();defs=[]
   for w in c['pages']:
    q=Compact(b[a:end]);h=q.val(12);assert a==w['offset'] and a+q.i==w['payload'] and a+q.i+h[3]==w['end'] and h[5][1]==w['rows'];payload=b[a+q.i:w['end']];assert 4 in h and (h[4]&0xffffffff)==zlib.crc32(payload);raw=payload if md[4]==0 else zd.decompress(payload,max_output_size=h[2]);assert len(raw)==h[2];ll=struct.unpack_from('<I',raw)[0];lv=levels(raw[4:4+ll],w['rows']);v=raw[4+ll:];assert sha(bytes(lv))==w['valid_sha'] and sum(lv)==w['nonnull']
    if w['mode']=='alp':
     assert h[5][2]==10;nn,_,d,_=alp(v,w['width']);assert nn==w['nonnull'];alp_pages+=1
     vs=1<<v[2];indices=[i for i,z in enumerate(lv) if z];offsets=list(struct.unpack_from('<'+'I'*((nn+vs-1)//vs),v,7));ends=offsets[1:]+[len(v)-7];base=sum(p['rows'] for p in c['pages'] if p['offset']<w['offset'])
     for vi,(lo,hi) in enumerate(zip(offsets,ends)):
      a0=vi*vs;a1=min(nn,a0+vs);rsha=sha(b''.join(struct.pack('<q',base+i) for i in indices[a0:a1]));vectors.append(dict(group=gi,column=ci,page=c['pages'].index(w),vector=vi,width=w['width'],values=a1-a0,value_sha=sha(d[a0*w['width']:a1*w['width']]),row_sha=rsha,vector_bytes=hi-lo,crc=True))
    else:assert h[5][2]==0;d=v;plain_pages+=1
    assert sha(d)==w['raw_sha'];expected+=d;defs+=lv;pages+=1;values+=w['nonnull'];a=w['end']
   assert a==end
   if c['pages'][0]['mode']=='plain':
    q=f.read_row_group(gi,columns=[c['name']]).column(0).combine_chunks();ok=q.is_valid().to_numpy(zero_copy_only=False);ww=c['pages'][0]['width'];actual=np.frombuffer(q.buffers()[1],dtype='<u'+str(ww),count=len(q))[ok].tobytes();assert actual==expected and ok.astype('u1').tolist()==defs
 receipts.append(dict(file=x['file'],sha=x['sha'],pages=pages,alp_pages=alp_pages,plain_pages=plain_pages,nonnull=values,rows=x['rows'],groups=len(x['groups']),vectors=vectors))
print(json.dumps(receipts,indent=2))
