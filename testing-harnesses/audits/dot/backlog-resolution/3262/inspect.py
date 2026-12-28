import pathlib,sys,json,hashlib,base64,struct,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);r=base/'zs-pq-incumbent3262';out=[]
s=pathlib.Path('studies/3246/project.py').read_text();exec(s[:s.index('base=pathlib.Path(sys.argv[1])')])
for tag in ['v1.1.0','v2.0.0']:
 src=base/'zs-geo-metadata3261'/f'split-{tag}.parquet';f=pq.ParquetFile(src,page_checksum_verification=True,arrow_extensions_enabled=False)
 sm=f.metadata.metadata;orig=sm[b'geo'];geo=json.loads(orig)
 for i,sel in enumerate([[],[0],[1],[1,2],[0,1,2,3,4]]):
  p=r/f'{src.name}-{i}.parquet';g=pq.ParquetFile(p,page_checksum_verification=True,arrow_extensions_enabled=False);m=g.metadata.metadata
  vals=g.read();exp=pa.concat_tables([f.read_row_group(j)for j in sel])if sel else pa.Table.from_batches([],schema=f.schema_arrow)
  assert vals.equals(exp)
  kinds=sorted({('Polygon'if struct.unpack_from(('<' if w[0] else '>')+'I',w,1)[0]==3 else 'MultiPolygon')for w in vals['geometry'].to_pylist()})
  raw=m[b'geo'];gg=json.loads(raw);embedded=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema']))).metadata[b'geo']
  decl=gg['columns']['geometry']['geometry_types']
  out.append(dict(file=p.name,selected=sel,rows=vals.num_rows,sha=sha(p.read_bytes()),geo_unchanged=raw==orig,embedded_equal=embedded==raw,declared_types=decl,actual_types=kinds,known_types_correct=not decl or sorted(decl)==kinds,bbox_retained='bbox'in gg['columns']['geometry']))
for name in ['data_index_bloom_encoding_stats.parquet','data_index_bloom_encoding_with_length.parquet']:
 p=r/f'{name}-0.parquet';b=p.read_bytes();n=struct.unpack_from('<I',b,len(b)-8)[0];rd=Reader(b,len(b)-8-n);f=rd.st();md=val(val(val(f,4)[1][0],1)[1][0],3);g=pq.read_table(p,page_checksum_verification=True);src=pq.read_table(base/'zs-pq-bloom3249'/name,page_checksum_verification=True);assert g.equals(src)
 out.append(dict(file=p.name,rows=g.num_rows,sha=sha(b),bloom_preserved=14 in md,declared_length=val(md,15)if 15 in md else None))
print(json.dumps(out,indent=2))
