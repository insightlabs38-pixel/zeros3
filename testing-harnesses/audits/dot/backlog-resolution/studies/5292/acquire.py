import hashlib,json,pathlib,urllib.request
root=pathlib.Path('/tmp/zs-netcdf5292-originals');root.mkdir(exist_ok=True)
outfile=pathlib.Path(__file__).parent/'out'/'originals.json'
repos=[('pydata/xarray-data','master',['air_temperature.nc','basin_mask.nc','eraint_uvz.nc','tiny.nc']),('scipy/scipy','main',['scipy/io/tests/data/example_1.nc','scipy/io/tests/data/example_2.nc','scipy/io/tests/data/example_3_maskedvals.nc']),('Unidata/netcdf-c','main',['nc_test/f03tst_open_mem.nc','nc_test4/ref_tst_dims.nc','ncdump/ref_nccopy3_subset.nc','ncdump/ref_null_byte_padding_test.nc'])]
rows=[]
old=json.loads(outfile.read_text()) if outfile.exists() else None
for repo,ref,paths in repos:
 sha=next((r['commit'] for r in old or [] if r['repo']==repo),None)
 if not sha:sha=json.load(urllib.request.urlopen(f'https://api.github.com/repos/{repo}/commits/{ref}',timeout=30))['sha']
 for f in paths:
  data=urllib.request.urlopen(f'https://raw.githubusercontent.com/{repo}/{sha}/{f}',timeout=45).read()
  name=repo.replace('/','-')+'-'+pathlib.Path(f).name
  row={'repo':repo,'commit':sha,'path':f,'name':name,'length':len(data),'sha256':hashlib.sha256(data).hexdigest(),'git':hashlib.sha1(('blob %d\0'%len(data)).encode()+data).hexdigest(),'magic':data[:4].hex()}
  if data[:3]==b'CDF':(root/name).write_bytes(data)
  rows.append(row)
if old is not None:assert rows==old
outfile.write_text(json.dumps(rows,indent=2)+'\n')
print(json.dumps(rows,indent=2))
