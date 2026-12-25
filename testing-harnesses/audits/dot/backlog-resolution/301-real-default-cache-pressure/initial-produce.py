from pathlib import Path
import hashlib,sys
import pyarrow as pa
import pyarrow.parquet as pq
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
paths=[root/'data/Apache_2k.log',root/'data/HDFS_2k.log',root/'hold-data/Linux_2k.log']
data=[[x for x in p.read_bytes().splitlines() if x] for p in paths]
for k in range(48):
 cols=[704,896,1024,1216][k%4]; rows=128; fields={};lines=data[k%3]
 for c in range(cols):
  vals=[]
  for i in range(rows):
   li=lines[(i*37+c*13+k*31)%len(lines)]
   j=(c*17+i*3+k*5)%len(li)
   if c%8==0:vals.append((li+li)[j:j+min(12,len(li))].decode('utf-8','replace'))
   else:vals.append(int.from_bytes((li+li)[j:j+4].ljust(4,b'\0'),'little',signed=True))
  fields['sample_%04d'%c]=pa.array(vals,type=pa.string() if c%8==0 else pa.int32())
 t=pa.table(fields);p=out/f'{k:02d}-{cols}.parquet';stats=(k%5!=0);codec='NONE' if k%7==0 else 'snappy'
 pq.write_table(t,p,compression=codec,use_dictionary=False,row_group_size=32,data_page_version='1.0',write_statistics=stats)
 assert pq.read_table(p).equals(t)
 b=p.read_bytes();print(p.name,len(b),cols,stats,codec,hashlib.sha256(b).hexdigest(),flush=True)
print('pyarrow',pa.__version__)
for p in paths:print(p.name,hashlib.sha256(p.read_bytes()).hexdigest())
