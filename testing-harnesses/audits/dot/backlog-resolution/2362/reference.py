import argparse,hashlib,io,json,struct,tarfile
from pathlib import Path
import numpy as np
import scipy,scipy.io,scipy.sparse
PIN="f8e645f41ada53076a6db80f760d4f40237c310d2cedff19177760141a2cbd19"
def sha(x):return hashlib.sha256(x).hexdigest()
def pack(field,x):
 if field=="pattern":return b""
 if field=="integer":return struct.pack("<q",int(x))
 if field=="real":return struct.pack("<d",float(x))
 if field=="complex":return struct.pack("<dd",float(x.real),float(x.imag))
 raise ValueError(field)
def canon(rr,cc,values,field):
 return b"".join(struct.pack("<IIQ",int(r),int(c),i)+pack(field,v) for i,(r,c,v) in enumerate(zip(rr,cc,values)))
def independent(b):
 lines=b.decode("ascii").splitlines();h=lines[0].split();assert h[:3]==["%%MatrixMarket","matrix","coordinate"] and h[4]=="general";field=h[3]
 ls=[l for l in lines[1:] if l and not l.startswith("%")];nr,nc,nnz=map(int,ls[0].split());r=[];c=[];v=[]
 for l in ls[1:]:
  row=l.split();r.append(int(row[0])-1);c.append(int(row[1])-1)
  if field=="pattern":assert len(row)==2;v.append(1)
  elif field=="integer":assert len(row)==3;v.append(int(row[2]))
  elif field=="real":assert len(row)==3;v.append(float(row[2]))
  elif field=="complex":assert len(row)==4;v.append(complex(float(row[2]),float(row[3])))
  else:raise ValueError(field)
 assert len(r)==nnz and all(0<=i<nr for i in r) and all(0<=i<nc for i in c)
 return field,r,c,v
def main():
 p=argparse.ArgumentParser();p.add_argument("archive",type=Path);p.add_argument("out",type=Path);args=p.parse_args()
 raw=args.archive.read_bytes();assert sha(raw)==PIN
 with tarfile.open(fileobj=io.BytesIO(raw)) as t:
  src=t.extractfile("extr1b/extr1b_A_01.mtx").read();a=scipy.io.mmread(io.BytesIO(src)).tocoo()
 rr=a.row[:64].astype(np.int64).copy();cc=a.col[:64].astype(np.int64).copy();vv=a.data[:64].astype(np.float64).copy()
 # Explicit controlled duplicate occurrences at real source coordinates; no external claim about duplicate dataset prevalence.
 r=np.concatenate([rr,rr[:4],rr[:4],rr[4:8]])
 c=np.concatenate([cc,cc[:4],cc[:4],cc[4:8]])
 vals=np.concatenate([vv,-vv[:4],np.zeros(4),np.array([-0.,0.,-0.,0.])])
 iv=np.arange(len(r),dtype=np.int64);iv[-8:]=[2**53+1,-2**53-1,2**63-1,-2**63,2**53+3,-2**53-3,0,0]
 cv=vals.astype(np.complex128);cv.imag=np.concatenate([vv[::-1],vv[:4],-vv[:4],np.array([0.,-0.,0.,-0.])])
 cases=[("real",vals),("integer",iv),("complex",cv),("pattern",np.ones(len(r),np.float64))]
 out={"source_sha256":sha(src),"scipy":scipy.__version__,"numpy":np.__version__,"cases":[]}
 for field,values in cases:
  a=scipy.sparse.coo_matrix((values,(r,c)),shape=(2836,2836))
  f=io.BytesIO();scipy.io.mmwrite(f,a,field=field,symmetry="general",precision=17);raw=f.getvalue()
  typed,ir,ic,iv=independent(raw);assert typed==field
  read=scipy.io.mmread(io.BytesIO(raw)).tocoo()
  text_sem=canon(ir,ic,iv,field);read_sem=canon(read.row,read.col,read.data,field);assert text_sem==read_sem
  intended=canon(r,c,values,field)
  orig={(int(i),int(j)) for i,j in zip(r,c)}
  assert len(read.data)==len(r) and len({(int(i),int(j)) for i,j in zip(read.row,read.col)})==len(orig)
  # Only algebraic conversion, not original record preservation. integer aggregation may overflow, don't claim sum accuracy.
  csr=read.tocsr();c1=csr.tocoo();coalesced=canon(c1.row,c1.col,c1.data,field)
  ordered=all(int(x)==int(y) for x,y in zip(read.row,r)) and all(int(x)==int(y) for x,y in zip(read.col,c))
  differing=sum(pack(field,x)!=pack(field,y) for x,y in zip(read.data,values)) if ordered else None
  explicit_zero=sum(v==0 for v in read.data)
  signzero=sum(np.signbit(float(v.real)) and v.real==0 for v in read.data) if field in ("real","complex") else None
  out["cases"].append({"field":field,"emitted_sha256":sha(raw),"emitted_bytes":len(raw),"records":len(read.data),"unique_coordinates":len(orig),"coalesced_records":csr.nnz,"typed_semantic_sha256":sha(text_sem),"coalesced_semantic_sha256":sha(coalesced),"input_typed_sha256":sha(intended),"same_input_record_order":ordered,"input_bitwise_exact":text_sem==intended,"producer_or_reader_changed_values":differing,"explicit_zero_records":int(explicit_zero),"negative_zero_real_records":int(signzero) if signzero is not None else None,"integer_exact_above_2p53":[int(v) for v in read.data if abs(int(v))>2**53] if field=="integer" else None})
 # Actual producer storage-symmetry transformations: raw stored triangle vs expanded typed semantic matrix.
 sym=[]
 for kind,field in (("symmetric","real"),("skew-symmetric","real"),("hermitian","complex")):
  rr=[];cc=[];values=[]
  for i in range(4):
   for j in range(i):
    x=float(vv[i*4+j]);v=complex(x,float(vv[j*4+i])) if field=="complex" else x
    rr.extend([i,j]);cc.extend([j,i]);values.extend([v,-v if kind=="skew-symmetric" else v.conjugate() if kind=="hermitian" else v])
   if kind!="skew-symmetric":rr.append(i);cc.append(i);values.append(float(vv[i]))
  a=scipy.sparse.coo_matrix((np.array(values),(rr,cc)),shape=(4,4))
  f=io.BytesIO();scipy.io.mmwrite(f,a,field=field,symmetry=kind,precision=17);raw=f.getvalue()
  assert raw.splitlines()[0].decode().endswith(kind)
  # Parse the stored lower triangle using the independent parser, then expand under the declared mathematical symmetry.
  _,r,c,v=independent(raw.replace(kind.encode(),b"general",1));records={}
  for i,j,x in zip(r,c,v):
   assert i>=j and (i,j) not in records;records[i,j]=pack(field,x)
   if i!=j:records[j,i]=pack(field,-x if kind=="skew-symmetric" else x.conjugate() if kind=="hermitian" else x)
  m=scipy.io.mmread(io.BytesIO(raw)).tocoo();read={(int(i),int(j)):pack(field,x) for i,j,x in zip(m.row,m.col,m.data)}
  assert read==records and len(read)==len(m.data)
  intended={(int(i),int(j)):pack(field,x) for i,j,x in zip(rr,cc,values)}
  assert intended==read
  sem=b"".join(struct.pack("<II",*k)+v for k,v in sorted(read.items()))
  sym.append({"symmetry":kind,"field":field,"stored_records":len(r),"expanded_records":len(read),"emitted_sha256":sha(raw),"semantic_sha256":sha(sem)})
 out["symmetry_controls"]=sym
 args.out.write_text(json.dumps(out,indent=2)+"\n")
if __name__=="__main__":main()
