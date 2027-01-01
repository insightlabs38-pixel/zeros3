from pathlib import Path
import json,struct,xml.etree.ElementTree as ET,hashlib,sys
import numpy as np
def req(x,msg):
 if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a);return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes()
def meta(n):
 m=n.find('MetaData');return {}if m is None else{x.findtext('Name'):x.findtext('Value')for x in m.findall('MD')}
def volume(m):
 v=m.find('Volume')
 if v is None:return None,None
 shape=[int(x)for x in v.attrib['VolumeDimensions'].split(',')];t=v.find('TransformationMatrixVoxelIndicesIJKtoXYZ');aff=np.array([float(x)for x in t.text.split()]).reshape(4,4);aff[:3,:]*=10**(int(t.attrib['MeterExponent'])+3);return shape,aff.tolist()
def voxels(text,shape):
 v=[int(x)for x in text.split()]if text else [];req(len(v)%3==0,'voxel triples');rows=[v[i:i+3]for i in range(0,len(v),3)]
 req(shape is not None and all(all(0<=x<n for x,n in zip(row,shape))for row in rows)or not rows,'voxel bounds');return rows
def axis(m,n):
 typ=m.attrib['IndicesMapToDataType'];d={'size':n}
 if typ=='CIFTI_INDEX_TYPE_BRAIN_MODELS':
  shape,aff=volume(m);names=[];voxel=[];vertex=[];nv={}
  for b in m.findall('BrainModel'):
   a=b.attrib;off,c=int(a['IndexOffset']),int(a['IndexCount']);req(off==len(names)and c>0,'brain model contiguous extent');name=a['BrainStructure'];names.extend([name]*c)
   if a['ModelType']=='CIFTI_MODEL_TYPE_VOXELS':
    vs=voxels(b.findtext('VoxelIndicesIJK'),shape);req(len(vs)==c,'voxel count');voxel.extend(vs);vertex.extend([-1]*c)
   elif a['ModelType']=='CIFTI_MODEL_TYPE_SURFACE':
    size=int(a['SurfaceNumberOfVertices']);vs=[int(x)for x in b.findtext('VertexIndices').split()];req(len(vs)==c and all(0<=x<size for x in vs),'vertex count/bounds');req(name not in nv or nv[name]==size,'vertex geometry');nv[name]=size;vertex.extend(vs);voxel.extend([[-1,-1,-1]]*c)
   else:raise ValueError('model type')
  req(len(names)==n,'brain axis count');d.update(type='BrainModelAxis',names=names,voxel=voxel,vertex=vertex,nvertices=nv,volume_shape=shape,affine=aff)
 elif typ=='CIFTI_INDEX_TYPE_PARCELS':
  shape,aff=volume(m);nv={v.attrib['BrainStructure']:int(v.attrib['SurfaceNumberOfVertices'])for v in m.findall('Surface')};names=[];vs=[];vertices=[]
  for p in m.findall('Parcel'):
   names.append(p.attrib['Name']);vs.append(voxels(p.findtext('VoxelIndicesIJK'),shape));z={}
   for v in p.findall('Vertices'):
    k=v.attrib['BrainStructure'];indices=[int(x)for x in v.text.split()];req(k in nv and all(0<=x<nv[k]for x in indices),'parcel vertices');z[k]=indices
   vertices.append(z)
  req(len(names)==n,'parcel count');d.update(type='ParcelsAxis',names=names,voxels=vs,vertices=vertices,nvertices=nv,volume_shape=shape,affine=aff)
 elif typ=='CIFTI_INDEX_TYPE_SERIES':
  a=m.attrib;req(int(a['NumberOfSeriesPoints'])==n,'series length');scale=10**int(a['SeriesExponent']);d.update(type='SeriesAxis',start=float(a['SeriesStart'])*scale,step=float(a['SeriesStep'])*scale,unit=a['SeriesUnit'])
 elif typ in ('CIFTI_INDEX_TYPE_SCALARS','CIFTI_INDEX_TYPE_LABELS'):
  r=m.findall('NamedMap');req(len(r)==n,'named map count');d.update(type='ScalarAxis'if typ.endswith('SCALARS')else'LabelAxis',names=[v.findtext('MapName')for v in r],meta=[meta(v)for v in r])
  if typ.endswith('LABELS'):d['labels']=[{l.attrib['Key']:[l.text,[float(l.attrib[k])for k in ('Red','Green','Blue','Alpha')]]for l in v.findall('LabelTable/Label')}for v in r]
 else:raise ValueError(typ)
 return d
def read(path,x):
 b=path.read_bytes();o='<'if struct.unpack_from('<i',b)[0]==540 else'>';req(struct.unpack_from(o+'i',b)[0]==540 and b[4:12]==b'n+2\0\r\n\x1a\n','single NIfTI2');dim=struct.unpack_from(o+'8q',b,16);req(dim[0]in(6,7)and dim[1:5]==(1,1,1,1),'CIFTI matrix dims');shape=dim[5:dim[0]+1];req(tuple(x['shape'])==shape,'matrix shape')
 offset=struct.unpack_from(o+'q',b,168)[0];intent=struct.unpack_from(o+'i',b,504)[0];req(offset==x['offset']and b[540]==1 and 3000<=intent<=3099,'offset/intent');xml=[];at=544
 while at<offset:
  n,c=struct.unpack_from(o+'2i',b,at);req(n>=16 and n%16==0 and at+n<=offset,'extension extent')
  if c==32:xml.append(b[at+8:at+n].rstrip(b'\0'))
  at+=n
 req(len(xml)==1 and at==offset,'one CIFTI extension');r=ET.fromstring(xml[0]);req(r.tag=='CIFTI'and r.attrib['Version']in('2','2.0'),'CIFTI version')
 axes=[None]*len(shape)
 for m in r.findall('Matrix/MatrixIndicesMap'):
  for i in [int(v)for v in m.attrib['AppliesToMatrixDimension'].split(',')]:
   req(0<=i<len(shape)and axes[i]is None,'axis map exactly once');axes[i]=axis(m,shape[i])
 req(all(v is not None for v in axes),'complete axes')
 for a,expected in zip(axes,x['axes']):
  for k in expected:
   if k=='affine':req((a[k]is None and expected[k]is None)or np.allclose(a[k],expected[k],rtol=1e-8,atol=1e-8),'affine')
   else:req(a[k]==expected[k],(x['label'],k,a[k],expected[k]))
 code,bits=struct.unpack_from(o+'2h',b,12);dtype=np.dtype(o+{4:'i2',16:'f4',64:'f8'}[code]);req(bits==dtype.itemsize*8 and dtype.str==x['dtype'],'numeric type')
 a=np.frombuffer(b[offset:],dtype=dtype).reshape(shape,order='F');req(sha(canon(a))==x['raw_sha'],'whole matrix')
 for q in x['queries']:
  sl=tuple(slice(l,h)for l,h in zip(q['lo'],q['hi']));req(sha(canon(a[sl]))==q['raw_sha'],'selected matrix')
 return dict(label=x['label'],shape=shape,offset=offset,intent=intent,xml_bytes=len(xml[0]),xml_sha=sha(xml[0]),axes=axes,queries=len(x['queries']),exact=True)
def main():
 root=Path(sys.argv[1]);x=json.load(open('studies/5269/out/producer.json'));print(json.dumps([read(root/r['label'],r)for r in x],indent=2,sort_keys=True))
if __name__=='__main__':main()
