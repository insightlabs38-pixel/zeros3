import pathlib,sys,hashlib,json,struct,pyarrow as pa,pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True)
class GeoWKB(pa.ExtensionType):
 def __init__(self,meta):self.meta=meta;super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return json.dumps(self.meta,separators=(',',':')).encode()
 @classmethod
 def __arrow_ext_deserialize__(cls,st,ser):return cls(json.loads(ser))
sha=lambda b:hashlib.sha256(b).hexdigest()
reports=[]
for tag,source_sha in [('v1.1.0','f3e4bf0b0376904f851057d2047bb69e81dce913f2ff1aabe8a4dc1ec0789bc2'),('v2.0.0','ff90b4800d71b94c6f0e2bb813835f6d85828a82d991a1fe71c80cc756f38767')]:
 p=src/f'example-{tag}.parquet';assert sha(p.read_bytes())==source_sha
 f=pq.ParquetFile(p,arrow_extensions_enabled=False);t=f.read();meta=f.metadata.metadata;b=meta[b'geo'];geo=json.loads(b)
 # The authoritative official geo metadata and embedded Arrow copy must match.
 import base64
 schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(meta[b'ARROW:schema'])))
 assert schema.metadata[b'geo']==b
 if tag=='v2.0.0':
  i=t.schema.get_field_index('geometry');c=t['geometry'].combine_chunks();ext=json.loads(t.schema.field(i).metadata[b'ARROW:extension:metadata'])
  t=t.set_column(i,'geometry',pa.ExtensionArray.from_storage(GeoWKB(ext),c))
 t=t.replace_schema_metadata({b'geo':b})
 q=root/f'split-{tag}.parquet';pq.write_table(t,q,row_group_size=1,compression='zstd',write_page_checksum=True,write_page_index=True,store_schema=True)
 g=pq.ParquetFile(q,arrow_extensions_enabled=False);mm=g.metadata.metadata
 assert mm[b'geo']==b and pa.ipc.read_schema(pa.BufferReader(base64.b64decode(mm[b'ARROW:schema']))).metadata[b'geo']==b
 assert g.read()['geometry'].to_pylist()==f.read()['geometry'].to_pylist() and g.metadata.num_row_groups==5
 # Geometry type is independently derived from actual first WKB header.
 def kind(w):
  return struct.unpack_from(('<'if w[0] else '>')+'I',w,1)[0]
 groups=[dict(group=i,type=kind(g.read_row_group(i)['geometry'][0].as_py()),geo_stats=next((g.metadata.row_group(i).column(j).to_dict().get('geo_statistics') for j in range(g.metadata.num_columns) if g.metadata.row_group(i).column(j).path_in_schema=='geometry'),None))for i in range(5)]
 reports.append(dict(file=q.name,source=p.name,source_sha=source_sha,wire_sha=sha(q.read_bytes()),bytes=q.stat().st_size,rows=g.metadata.num_rows,groups=groups,metadata_sha=sha(b),geometry_types=geo['columns']['geometry']['geometry_types'],version=tag))
print(json.dumps(reports,indent=2))
