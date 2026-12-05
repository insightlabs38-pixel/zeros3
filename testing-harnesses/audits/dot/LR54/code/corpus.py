"""Copy original IEEE bits, except explicitly marked NOAA decimal-derived controls."""
import csv, hashlib, json, pathlib, struct, sys
import numpy as np
import pyarrow.parquet as pq
import pyarrow.compute as pc
arrow, gpt, assets, out = map(pathlib.Path, sys.argv[1:])
out.mkdir(parents=True, exist_ok=True)
entries=[]
def record(name, data, width, original, selection):
    p=out/(name+f'.f{width*8}')
    p.write_bytes(data)
    entries.append([p.name,len(data)//width,hashlib.sha256(data).hexdigest(),original,selection])
for path, tag in [(arrow/'nyc-yellow-2024-02.parquet','yellow24'),(arrow/'nyc-green-2025-01.parquet','green25')]:
    fl=pq.ParquetFile(path)
    columns=[x for x in ('trip_distance','fare_amount','tip_amount','tolls_amount','total_amount') if x in fl.schema.names]
    for col in columns:
        end=fl.read_row_group(fl.num_row_groups-1,columns=[col])[col]
        flat=pc.drop_null(end) if end.null_count else end
        data=b''.join(bytes(a.buffers()[1])[a.offset*8:(a.offset+len(a))*8] for a in flat.chunks)
        assert len(data)==len(flat)*8 and str(flat.type)=='double'
        record(tag+'-'+col,data[:1<<20],8,path.name,'last row group; first 131072 nonnull values; direct Arrow value bytes')
with gpt.open('rb') as f:
    n=int.from_bytes(f.read(8),'little'); header=json.loads(f.read(n))
    for k,v in sorted(header.items()):
        if k=='__metadata__' or v['dtype']!='F32': continue
        a,b=v['data_offsets']
        if b-a<16384: continue
        f.seek(8+n+a); record('weights-'+k,f.read(b-a),4,gpt.name,f'F32 tensor byte range {a}:{b} after header')
for path in sorted(assets.glob('*part.f32')):
    b=path.read_bytes()
    if len(b)==2<<20:
        origin=0 if path.name.startswith("cloud-") else 3244032
        for s in (0,1):
            record(path.stem+f'-{s}',b[s<<20:(s+1)<<20],4,path.name,f'untouched original little-endian range {origin+(s<<20)}:{origin+((s+1)<<20)}')
p=assets/'central-park.csv'
if p.exists():
    with p.open() as f:
        rows=list(csv.DictReader(f))
    for col in ('TMAX','TMIN','PRCP'):
        xs=[r[col] for r in rows if '1900-01-01'<=r['DATE']<'2025-01-01' and r.get(col)]
        record('noaa-'+col,np.asarray([int(x)/10 for x in xs],dtype='<f8').tobytes(),8,p.name,'1900–2024 GHCNd integers divided by 10; derived as binary64')
for w in (4,8):
    seq={8:[0,1,0x8000000000000000,0x8000000000000001,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000001,0x7ff0000000000001,0xfff8000000001234,0x4340000000000001,0x0010000000000000,0x3fb999999999999b],4:[0,1,0x80000000,0x80000001,0x7f800000,0xff800000,0x7fc00001,0x7f800001,0xffc01234,0x4b800001,0x00800000,0x3dccccce]}[w]
    fmt='<'+('f' if w==4 else 'd')
    a=bytearray()
    for i in range(16897):
        j=i%97
        if j<len(seq): a+=seq[j].to_bytes(w,'little')
        else: a+=struct.pack(fmt,((i*83)%3147-1700)/(10**(i%4)))
    record('control',bytes(a),w,'generated','separate IEEE exactness controls, not a storage score')
with (out/'manifest.tsv').open('w') as f:
    f.write('file\tvalues\tsha256\toriginal\tselection\n')
    for row in entries:f.write('\t'.join(map(str,row))+'\n')
