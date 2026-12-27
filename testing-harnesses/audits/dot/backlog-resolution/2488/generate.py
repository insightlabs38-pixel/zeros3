import pathlib,sys,json,hashlib
import pyarrow as pa,pyarrow.parquet as pq
source=pathlib.Path(sys.argv[1]).read_bytes();lines=source.decode().splitlines()
d=pathlib.Path(sys.argv[2]);d.mkdir(exist_ok=True,parents=True)
result=[]
for n,groups,codec in [(16,16,'snappy'),(64,4,'snappy'),(256,4,'snappy'),(1024,4,'snappy'),(256,32,'none')]:
    arr=[pa.array(lines[1000+g*256:1128+g*256]) for g in range(groups)]
    table=pa.Table.from_arrays([arr[i%groups] for i in range(n)],names=[f'field_{i:04}' for i in range(n)])
    p=d/f'c{n}-g{groups}-{codec}.parquet'
    pq.write_table(table,p,compression=codec,use_dictionary=False,row_group_size=64,data_page_size=4096,write_statistics=True)
    assert pq.read_table(p).equals(table)
    out=p.read_bytes()
    result.append(dict(name=p.name,columns=n,groups=groups,rows=table.num_rows,size=len(out),sha256=hashlib.sha256(out).hexdigest(),producer=pa.__version__,source=hashlib.sha256(source).hexdigest()))
(d/'manifest.json').write_text(json.dumps(result,indent=2)+'\n')
