import json,hashlib,pathlib,random,struct,sys,warnings,subprocess,concurrent.futures,os
import laspy,numpy as np
root=pathlib.Path(sys.argv[1]);src=json.loads(pathlib.Path(__file__).with_name('sources.json').read_text());out=[]
def sha(b):return hashlib.sha256(b).hexdigest()
def parse(b):
 if len(b)<227 or b[:4]!=b'LASF':raise ValueError('signature')
 def get(fmt,o):return struct.unpack_from('<'+fmt,b,o)[0]
 major,minor=b[24:26]
 if major!=1 or minor>5:raise ValueError('version')
 expected=[227,227,227,235,375,393][minor];hs,po,nv,flag,width=struct.unpack_from('<HIIBH',b,94)
 fmt=flag&63;compressed=bool(flag&192)
 minsize=[20,28,26,34,57,63,30,36,38,59,67]
 if hs!=expected or hs>po or po>len(b) or fmt>=len(minsize) or width<minsize[fmt]:raise ValueError('header geometry')
 if fmt>5 and minor<4 or minor==5 and fmt<6 or fmt in (4,5) and minor<3:raise ValueError('point format version')
 legacy=get('I',107);extended=get('Q',247) if minor>=4 else 0
 compatibility=[]
 if minor>=4 and fmt>=6 and legacy:
  if minor!=4 or legacy!=extended:raise ValueError('legacy new format count conflict')
  compatibility.append('LAS1.4 new-format legacy count is nonzero but equals extended count; physical-only compatibility')
 count=legacy if minor<4 or legacy else extended
 waveform=get('Q',227) if minor>=3 else 0;ev=get('Q',235) if minor>=4 else 0;ne=get('I',243) if minor>=4 else 0
 if nv>(po-hs)//54 or ne>(len(b)-ev)//60 or bool(ev)!=bool(ne) or ev>len(b):raise ValueError('record counts')
 def vr(o,n,limit):
  a=[];header=60 if limit==8 else 54;code='Q' if limit==8 else 'H'
  for _ in range(n):
   if o>len(b)-header:raise ValueError('record header')
   user=b[o+2:o+18];rid=get('H',o+18);size=get(code,o+20)
   if size>len(b)-o-header:raise ValueError('record extent')
   a.append(dict(header=o,payload=o+header,size=size,user=user.hex(),id=rid,sha=sha(b[o+header:o+header+size])));o+=header+size
  return a,o
 vs,ve=vr(hs,nv,2)
 if ve>po:raise ValueError('VLR crosses point data')
 if compressed:
  if not any(bytes.fromhex(x['user']).rstrip(b'\0')==b'laszip encoded' and x['id']==22204 for x in vs):raise ValueError('compressed format without LASzip VLR')
  pe=ev if ne else len(b)
 else:
  pe=po+width*count
 if pe>len(b) or pe<po or (ne and ev<pe):raise ValueError('point data extent')
 es,ee=vr(ev,ne,8) if ne else ([],pe)
 if waveform and (waveform<pe or waveform>=len(b)):raise ValueError('waveform offset')
 rng=random.Random(4215);selected=[]
 ranges=[(0,hs),(hs,ve-hs),(ve,po-ve),(po,pe-po)]
 if ne:ranges.extend([(pe,ev-pe),(ev,ee-ev),(ee,len(b)-ee)])
 else:ranges.append((pe,len(b)-pe))
 for o,n in ranges:
  if n:selected.append(dict(off=o,size=n,sha=sha(b[o:o+n])))
 if not compressed and count:
  for i in sorted(set([0,count-1,count//2]+[rng.randrange(count) for _ in range(64)])):
   off=po+i*width;selected.append(dict(off=off,size=width,sha=sha(b[off:off+width]),point=i))
 return dict(compatibility=compatibility,version=f'{major}.{minor}',format=fmt,rawFlag=flag,compressed=compressed,header=hs,pointOffset=po,pointSize=width,points=count,legacyCount=legacy,extendedCount=extended,pointEnd=pe,vlrs=vs,vlrEnd=ve,evlrs=es,evlrStart=ev,evlrEnd=ee,waveform=waveform,selected=selected,scaleBits=b[131:155].hex(),offsetBits=b[155:179].hex(),physicalPointSHA=sha(b[po:pe]))
def oracle(path):
 with warnings.catch_warnings(record=True) as w:
  warnings.simplefilter('always')
  d=laspy.read(path,laz_backend=laspy.LazBackend.Lazrs)
 a=d.points.array.tobytes();h=d.header
 return dict(version=str(h.version),points=h.point_count,format=d.point_format.id,pointSize=d.point_format.size,pointOffset=h.offset_to_point_data,decodedSHA=sha(a),decodedBytes=len(a),extraBytes=d.point_format.num_extra_bytes,vlrCount=len(h.vlrs),evlrCount=len(h.evlrs or []),warnings=[str(y.message) for y in w])
if len(sys.argv)>2 and sys.argv[2]=='--oracle':
 try:print(json.dumps({'oracle':oracle(root/sys.argv[3])},separators=(',',':')))
 except Exception as e:print(json.dumps({'oracleError':type(e).__name__+': '+str(e).replace(str(root),'<fixture-root>')},separators=(',',':')))
 sys.exit(0)
def work(x):
 p=root/x['local'];b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==x['git']
 r=dict(file=x['local'],sourceSHA=sha(b),size=len(b))
 try:r['physical']=parse(b)
 except (ValueError,struct.error) as e:r['physicalError']=str(e)
 if 'physical' not in r:
  r['oracleSkipped']='physical geometry refused before external allocation'
  return r
 q=r['physical']
 if q['points']*q['pointSize']>128<<20:
  r['oracleSkipped']='declared external decoded reference exceeds 128 MiB'
  return r
 try:
  p=subprocess.run([sys.executable,str(pathlib.Path(__file__).resolve()),str(root),'--oracle',x['local']],capture_output=True,text=True,check=True,timeout=15)
  r.update(json.loads(p.stdout))
 except subprocess.TimeoutExpired:r['oracleError']='bounded independent decoder timeout (15s)'
 except (subprocess.CalledProcessError,json.JSONDecodeError) as e:r['oracleError']=type(e).__name__
 if 'oracle' in r:
  r['oracleGeometryMatch']=all(q[k]==r['oracle'][k] for k in ['version','points','format','pointSize','pointOffset'])
  if not q['compressed']:r['oracleRawPointExact']=r['oracle']['decodedSHA']==sha(b[q['pointOffset']:q['pointEnd']]) and r['oracle']['decodedBytes']==q['pointEnd']-q['pointOffset']
 return r
with concurrent.futures.ThreadPoolExecutor(4) as ex:
 out=list(ex.map(work,src))
print(json.dumps(dict(laspy=laspy.__version__,numpy=np.__version__,rows=out),separators=(',',':')))
