import pathlib,shutil,json,hashlib,numpy as np,zarr,warnings
p=pathlib.Path(__file__).parent; root=p/'v2'
if root.exists():shutil.rmtree(root)
shutil.copytree(p.parent/'2110/v2',root)
def sha(x):return hashlib.sha256(x).hexdigest()
def meta():
 return {str(f.relative_to(root)):sha(f.read_bytes()) for f in root.rglob('*') if f.is_file() and f.name.startswith('.')}
def inspect(name,consolidated):
 g=zarr.open_group(str(root),mode='r',zarr_format=2,use_consolidated=consolidated)
 a=g[name];x=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'))
 return {'shape':list(a.shape),'sha':sha(x.tobytes()),'bytes':x.nbytes}
before=meta()
g=zarr.open_group(str(root),mode='a',zarr_format=2,use_consolidated=False)
a=g['gzip-f'];orig=a[...].copy();a[1:3,2:4,3:6]=19;orig[1:3,2:4,3:6]=19;assert np.array_equal(a[...],orig)
write=meta();assert before==write
row={'initial_metadata_exact_after_data_write':True,'before_resize_direct':inspect('gzip-f',False),'before_resize_consolidated':inspect('gzip-f',True)}
a.resize((67,25,53));target=np.full((67,25,53),a.fill_value,dtype=a.dtype);target[:65]=orig
assert np.array_equal(a[...],target)
resize=meta();row['resize_changed_metadata']=[k for k in before if resize.get(k)!=before[k]]
row['after_resize_direct']=inspect('gzip-f',False);row['after_resize_consolidated']=inspect('gzip-f',True)
zarr.consolidate_metadata(str(root));after=meta();row['reconsolidation_changed_metadata']=[k for k in resize if after.get(k)!=resize[k]]
row['reconsolidated_direct']=inspect('gzip-f',False);row['reconsolidated_consolidated']=inspect('gzip-f',True)
assert row['reconsolidated_direct']==row['reconsolidated_consolidated']
# Compare actual exact group metadata paths and raw JSON object equality.
raw=json.loads((root/'.zmetadata').read_text());assert raw['metadata']['gzip-f/.zarray']==json.loads((root/'gzip-f/.zarray').read_text())
row['consolidated_entry_count']=len(raw['metadata'])
print(json.dumps(row,indent=2));(p/'results.json').write_text(json.dumps(row,indent=2)+'\n')
