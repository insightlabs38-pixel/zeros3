#!/usr/bin/env python3
"""Write source-matched typed objects; run only if LR290's rate gate succeeds."""
import csv, hashlib, pathlib, struct, sys
import pyarrow as pa
import pyarrow.parquet as pq

source, out = map(pathlib.Path, sys.argv[1:])
def m4():
    p=source/'Hourly-train.csv'
    ordinary, unseen=[],[]
    for row in list(csv.reader(p.open()))[1:]:
        ident,*v=row
        values=[float(x) for x in v if x.strip() not in ('','NA')]
        if len(values)>=128:
            (unseen if int(ident[1:])%5==0 else ordinary).extend(values)
    return ordinary,unseen

def co2():
    p=source/'co2_mm_mlo.csv'
    return [float(row['average']) for row in csv.DictReader(l for l in p.open() if not l.startswith('#')) if 0<float(row['average'])<1500]

ordinary, unseen=m4()
print('label\tvalues\tfloatSha256\tcompression\tcompleteSha256\tbytes')
for label,values in (('m4-training',ordinary),('m4-held-out',unseen),('noaa-mlo',co2())):
    raw=b''.join(struct.pack('<d',x) for x in values)
    (out/(label+'.f64')).write_bytes(raw)
    t=pa.table({'value':pa.array(values,type=pa.float64())})
    for codec in ('NONE','SNAPPY'):
        dst=out/(label+'-'+codec.lower()+'.parquet')
        pq.write_table(t,dst,compression=codec,use_dictionary=False,data_page_size=4096,
                       write_batch_size=512,row_group_size=4096,data_page_version='2.0',
                       write_statistics=True)
        exact=pq.read_table(dst)['value'].to_pylist()
        assert b''.join(struct.pack('<d',x) for x in exact)==raw
        buf=dst.read_bytes()
        print(label,len(values),hashlib.sha256(raw).hexdigest(),codec,hashlib.sha256(buf).hexdigest(),len(buf),sep='\t')
