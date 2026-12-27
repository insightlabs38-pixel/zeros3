"""Official Atompack producer + independent binary range/decoded-byte and semantic receipts.
No imported ASE code; only literal reference dataset dictionaries from its pinned wheel.
"""
from pathlib import Path
import ast,hashlib,importlib.util,json,re,struct,sys,zipfile,zlib
import numpy as np
import backports.zstd as zstd
d=Path(sys.argv[1]);ext=Path(sys.argv[2])
spec=importlib.util.spec_from_file_location('_atompack_rs',ext)
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
sha=lambda b:hashlib.sha256(b).hexdigest()
ase=next(d.glob('ase-*.whl'))
def literal(raw,name):
 a=[x.value for x in ast.parse(raw).body if isinstance(x,ast.Assign) and any(isinstance(t,ast.Name) and t.id==name for t in x.targets)]
 assert len(a)==1
 return ast.literal_eval(a[0])
samples=[]
with zipfile.ZipFile(ase) as z:
 names=literal(z.read('ase/data/__init__.py'),'chemical_symbols')
 numbers={s:i for i,s in enumerate(names)}
 for member in ('ase/data/g2_1.py','ase/data/g2_2.py','ase/data/s22.py'):
  src=z.read(member);data=literal(src,'data')
  for key,row in sorted(data.items()):
   zs=np.array([numbers[s] for s in re.findall(r'[A-Z][a-z]?',row['symbols'])],dtype=np.uint8)
   variants=[('positions',row.get('enthalpy',row.get('interaction energy CC')))]
   if 's22' in member:
    for j,k in enumerate(('0.9','1.0','1.2','1.5','2.0')):
     if 'positions '+k in row:variants.append(('positions '+k,row['interaction energies s22x5'][j]))
   for k,ref in variants:
    xyz=np.array(row[k],dtype='<f8');assert xyz.shape==(len(zs),3)
    sample={'name':member.split('/')[-1]+'/'+key+'/'+k,'positions':xyz,'z':zs,'reference':float(ref),'meaning':'source-enthalpy' if 'g2_' in member else 'source-interaction-energy','source_sha':sha(src)}
    samples.append(sample)
print('exact scientific reference geometries',len(samples))
# Separate scalar meaning remains named as a source property, never claims a total energy or forces.
for codec in ('none','zstd'):
 p=d/('ase-exact-'+codec+'.atp');db=m.PyAtomDatabase(str(p),compression=codec,overwrite=True)
 for x in samples:
  mol=m.PyMolecule.from_arrays(x['positions'],x['z'],name=x['name'])
  mol.set_property('source_name',x['name'],scope='molecule')
  mol.set_property('source_scalar',x['reference'],scope='molecule')
  mol.set_property('source_meaning',x['meaning'],scope='molecule')
  db.add_molecule(mol)
 db.flush();del db
 db=m.PyAtomDatabase.open(str(p));assert len(db)==len(samples)
 for i,x in enumerate(samples):
  mol=db[i]
  assert mol.positions.dtype==np.float64 and mol.positions.tobytes()==x['positions'].tobytes()
  assert mol.atomic_numbers.tobytes()==x['z'].tobytes() and mol.get_property('source_name')==x['name']
  assert mol.get_property('source_scalar')==x['reference'] and mol.get_property('source_meaning')==x['meaning']
  assert mol.energy is None and mol.forces is None
 del db
def header(p):
 good=[]
 for off in (0,4096):
  b=p[off:off+4096]
  if len(b)!=4096 or b[:4]!=b'ATPK' or zlib.adler32(b[:-4])!=struct.unpack_from('<I',b,4092)[0]:continue
  ver,g,start,idx,sz,n=struct.unpack_from('<I5Q',b,4)
  if ver==2:good.append((g,start,idx,sz,n,b[48],struct.unpack_from('<I',b,56)[0]))
 return max(good)
files=[]
for p in sorted(d.glob('*.atp')):
 b=p.read_bytes();g,start,idx,sz,n,codec,record=header(b);assert sz==8+20*n and struct.unpack_from('<Q',b,idx)[0]==n
 db=m.PyAtomDatabase.open(str(p));assert len(db)==n
 rows=[]
 for i in range(n):
  off,stored,raw,atoms=struct.unpack_from('<QIII',b,idx+8+20*i)
  assert start<=off and off+stored<=idx
  payload=b[off:off+stored]
  dec=payload if codec==0 else zstd.decompress(payload)
  assert len(dec)==raw and struct.unpack_from('<I',dec)[0]==atoms
  mol=db[i];xyz=mol.positions;z=mol.atomic_numbers
  assert len(xyz)==atoms and len(z)==atoms
  stride=xyz.dtype.itemsize*3;assert dec[4:4+atoms*stride]==xyz.tobytes() and dec[4+atoms*stride:4+atoms*(stride+1)]==z.tobytes()
  rows.append({'offset':off,'stored':stored,'raw':raw,'atoms':atoms,'stride':stride,'encoded_sha':sha(payload),'raw_sha':sha(dec),'positions_sha':sha(xyz.tobytes()),'atomic_sha':sha(z.tobytes())})
 del db
 files.append({'file':p.name,'sha':sha(b),'bytes':len(b),'generation':g,'format':record,'codec':codec,'offset':idx,'length':sz,'records':rows})
doc={'ase_wheel_sha':sha(ase.read_bytes()),'source_members':sorted({(x['name'].split('/')[0],x['source_sha']) for x in samples}),'source_scientific_geometries':len(samples),'atompack_wheel_sha':sha(next(d.glob('atompack_db-*.whl')).read_bytes()),'files':files}
(d/'manifest.json').write_text(json.dumps(doc,separators=(',',':'))+'\n')
print([(f['file'],f['format'],f['codec'],len(f['records']),f['sha']) for f in files])
