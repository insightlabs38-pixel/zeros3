from pathlib import Path
import hashlib,sys,struct
import pyarrow as pa
import pyarrow.parquet as pq
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
sources=[root/'data/Apache_2k.log',root/'data/HDFS_2k.log',root/'hold-data/Linux_2k.log']
lines=[l for p in sources for l in p.read_bytes().splitlines() if l]
# Controlled-width table derived from genuine log byte windows, not random
# values nor a claim that these were the original logs' natural schemas.
for cols in [64,256,1024]:
 for stats in ([True,False] if cols==1024 else [True]):
  rows=128
  fields={}
  for c in range(cols):
   vals=[]
   for i in range(rows):
    line=lines[(i*37+c*13)%len(lines)]
    j=(c*17+i*3)%len(line)
    span=(line+line)[j:j+4].ljust(4,b'\0')
    if c%8==0:
      vals.append((line+line)[j:j+min(12,len(line))].decode('utf-8','replace'))
    else:
      vals.append(int.from_bytes(span,'little',signed=True))
   fields['feat_%04d'%c]=pa.array(vals,type=pa.string() if c%8==0 else pa.int32())
  t=pa.table(fields);p=out/('wide-%s-%s.parquet'%(cols,'stats' if stats else 'nostats'))
  pq.write_table(t,p,compression='snappy',use_dictionary=False,row_group_size=32,data_page_version='1.0',write_statistics=stats)
  assert pq.read_table(p).equals(t)
  b=p.read_bytes();print(p.name,len(b),struct.unpack('<I',b[-8:-4])[0],hashlib.sha256(b).hexdigest(),cols,rows,stats)
print("pyarrow",pa.__version__)
for p in sources:print(p.name,hashlib.sha256(p.read_bytes()).hexdigest())
