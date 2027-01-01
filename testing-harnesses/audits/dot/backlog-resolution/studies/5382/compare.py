import pathlib,json,struct,hashlib,tarfile,gzip,time,collections,numpy as np,openzl.ext as zl,zstandard as zstd,netCDF4 as nc
out=pathlib.Path(__file__).parent/'out';base=out.parent.parent
ref=json.load(open(base/'5375/out/search.json'))['pages']
def sha(b):return hashlib.sha256(b).hexdigest()
def model(name,expected):
 p=pathlib.Path('/tmp/zs-model5375')/(name+'.safetensors');b=p.read_bytes();assert sha(b)==expected
 n=struct.unpack('<Q',b[:8])[0];h=json.loads(b[8:8+n]);payload=memoryview(b)[8+n:];return {k:np.frombuffer(payload[v['data_offsets'][0]:v['data_offsets'][1]],'<u4')for k,v in h.items()if k!='__metadata__'and v['dtype']=='F32'}
sets={'bert-tiny':model('bert-tiny','7fb69ad9f6866d8983183c930e33828f326470bf6ad8bbb2ad4ed957a92e9414'),'minilm':model('minilm','53aa51172d142c89d9012cce15ae4d6cc0ca6895895114379cacb4fab128d9db')}
with tarfile.open('/tmp/zs-siftsmall5313.tgz')as z:
 b=z.extractfile('siftsmall_base.fvecs').read();d=struct.unpack('<i',b[:4])[0];sets['sift']={'base':np.frombuffer(b,'<u4').reshape(-1,d+1)[:,1:].copy().reshape(-1)}
b=gzip.open('/tmp/zs-mnist5343/t10k-images-idx3-ubyte.gz','rb').read();sets['mnist']={'base':np.frombuffer(b[16:],np.uint8).astype('<f4').view('<u4')}
source=[]
for r in ref:
 if r['split']!='holdout':continue
 a=sets[r['family']][r['tensor']][r['page']*16384:r['page']*16384+r['bytes']//4];assert sha(a.tobytes())==r['sha'];source.append((r['family'],r['tensor'],r['page'],a))
with nc.Dataset('/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc')as md:
 md.set_auto_maskandscale(False)
 for name in ('air','time'):
  a=np.asarray(md.variables[name][...]);typ=np.dtype('<u'+str(a.dtype.itemsize));u=np.ascontiguousarray(a.astype(a.dtype.newbyteorder('<'),copy=False)).view(typ).reshape(-1)
  page=65536//typ.itemsize;cnt=(len(u)+page-1)//page
  for i in np.unique(np.linspace(0,cnt-1,min(cnt,64),dtype=int)):source.append(('weather-'+name,name,int(i),u[i*page:(i+1)*page]))
class ZL:
 def __init__(self,name,level):
  self.c=zl.Compressor();self.c.set_parameter(zl.CParam.FormatVersion,zl.MAX_FORMAT_VERSION);self.c.set_parameter(zl.CParam.CompressionLevel,level)
  self.c.set_parameter(zl.CParam.ContentChecksum,1);self.c.set_parameter(zl.CParam.CompressedChecksum,1)
  self.c.select_starting_graph(getattr(zl.graphs,name)()(self.c));self.cc=zl.CCtx();self.cc.ref_compressor(self.c);self.dc=zl.DCtx()
 def encode(self,a):
  cc=zl.CCtx();cc.ref_compressor(self.c);return cc.compress([zl.Input(zl.Type.Numeric,a)])
 def decode(self,b):
  out=zl.DCtx().decompress(b);assert len(out)==1 and out[0].type==zl.Type.Numeric;return out[0].content.as_bytes()
codecs={f'openzl-{name}-{l}':ZL(name,l)for name,l in [('Compress',6),('Compress',7),('FieldLz',6)]}
zcs={n:zstd.ZstdCompressor(level=n,write_checksum=True)for n in (3,7)};zd=zstd.ZstdDecompressor();r=[]
for fam,tensor,i,a in source:
 raw=a.tobytes();entries={}
 for n,c in codecs.items():
  start=time.perf_counter_ns();b=c.encode(a);enc=time.perf_counter_ns()-start
  start=time.perf_counter_ns();d=c.decode(b);dec=time.perf_counter_ns()-start;assert d==raw
  entries[n]=dict(size=len(b),encode_ns=enc,decode_ns=dec)
 for n,c in zcs.items():
  start=time.perf_counter_ns();b=c.compress(raw);enc=time.perf_counter_ns()-start
  start=time.perf_counter_ns();d=zd.decompress(b);dec=time.perf_counter_ns()-start;assert d==raw
  entries[f'zstd-{n}']=dict(size=len(b),encode_ns=enc,decode_ns=dec)
 r.append(dict(family=fam,tensor=tensor,page=i,size=len(raw),sha=sha(raw),width=a.dtype.itemsize,codecs=entries))
 if len(r)%100==0:print('exact pages',len(r),flush=True)
(out/'compare.json').write_text(json.dumps(r,indent=2)+'\n')
for name in sorted(set(x['family']for x in r)):
 q=[x for x in r if x['family']==name];raw=sum(x['size']for x in q);print(name,len(q),raw)
 for op in q[0]['codecs']:
  size=sum(x['codecs'][op]['size']for x in q);enc=sum(x['codecs'][op]['encode_ns']for x in q);dec=sum(x['codecs'][op]['decode_ns']for x in q)
  print(' ',op,size,round(raw*1000/enc,2),round(raw*1000/dec,2))
