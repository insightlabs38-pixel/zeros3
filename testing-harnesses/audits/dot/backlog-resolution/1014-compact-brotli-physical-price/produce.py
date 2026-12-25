from pathlib import Path
import hashlib,sys
import pyarrow as pa, pyarrow.parquet as pq
root=Path(sys.argv[1]);out=Path(sys.argv[2])
cases=[
 ("hold-logs5",5,4096,511,True,[root/"f49-measure/hold-data/OpenSSH_2k.log",root/"f49-measure/hold-data/Spark_2k.log"]),
 ("hold-code7",7,8192,769,True,[root/"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt",root/"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"]),
 ("hold-logs9",9,32768,1024,False,[root/"f49-measure/hold-data/Zookeeper_2k.log",root/"f49-measure/hold-data/BGL_2k.log"])]
for name,quality,page,group,dictionary,paths in cases:
 rows=[]
 for p in paths:
  b=p.read_bytes();print("source",p.name,hashlib.sha256(b).hexdigest())
  lines=b.decode("utf8",errors="replace").splitlines()
  if len(lines)>4096:
   stride=max(1,len(lines)//4096);lines=lines[::stride][:4096]
  for i,line in enumerate(lines):rows.append((p.name,i,line,len(line),line.strip().split(" ",1)[0]))
 table=pa.table(dict(source=[r[0] for r in rows],seq=[r[1] for r in rows],text=[r[2] for r in rows],length=[r[3] for r in rows],prefix=[r[4] for r in rows]))
 path=out/(name+".parquet")
 pq.write_table(table,path,compression="brotli",compression_level=quality,use_dictionary=dictionary,data_page_size=page,row_group_size=group,data_page_version="1.0")
 assert pq.read_table(path).equals(table)
 print(name,len(rows),path.stat().st_size,hashlib.sha256(path.read_bytes()).hexdigest(),quality,page,group,dictionary,pa.__version__)
