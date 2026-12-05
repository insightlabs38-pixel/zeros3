import hashlib, pathlib, struct, sys
import numpy as np, pyarrow as pa, pyarrow.parquet as pq
dst,lr=map(pathlib.Path,sys.argv[1:]);dst.mkdir(parents=True,exist_ok=True)
n=65539
i=np.arange(n,dtype='int64')
sources={}
def col(name,t,d,valid=None):
    masks=None if valid is None else pa.py_buffer(np.packbits(valid,bitorder='little').tobytes())
    sources[name]=pa.Array.from_buffers(t,len(d)//t.byte_width,[masks,pa.py_buffer(d)])
real=(lr/'P-part-0.f32').read_bytes()[:4*n]
double=(lr/'yellow24-trip_distance.f64').read_bytes()[:8*n]
cols=[(np.frombuffer(real,dtype='<u4').copy(),23,0x7f800001,0x80000000),(np.frombuffer(double,dtype='<u8').copy(),257,0x7ff8000000000042,0x8000000000000000)]
for arr,period,nan,negzero in cols:
    arr[::period]=nan; arr[1::period]=negzero; arr[2::period]=1
    w=arr.dtype.itemsize; col(f'f{w*8}',pa.float32() if w==4 else pa.float64(),arr.tobytes(),i%19!=0)
for w in (3,4,8,12,16,31):
    z=((i[:,None]*17+np.arange(w)*23) ^ (i[:,None]>>4)).astype('uint8').tobytes()
    col(f'fixed{w}',pa.binary(w),z,i%37!=0)
    if w in (4,8):
        col(f'i{w*8}',pa.int32() if w==4 else pa.int64(),((i*88911)^(i>>4)).astype('<i'+str(w)).tobytes())
bss=pa.table(sources)
strings=pa.table({'place':pa.array([f'native-{(k*713)%4093:04x}/'+'x'*(k%19) if k%17 else None for k in range(n)]),
                 'id':pa.array(((i*7)%241).astype('<i4')), 'binary':pa.array([(f'v{j%41}'.encode()+b'\x9d'*(j%67)) if j%23 else None for j in range(n)]),
                 'b':pa.array([bool(k%11>2) if k%29 else None for k in range(n)])})
for version,codec,rows in [('1.0','NONE',65539),('2.0','SNAPPY',20013),('2.0','LZ4',32769)]:
    a=dst/f'bss-{version}-{codec}.parquet'
    pq.write_table(bss,a,use_dictionary=False,use_byte_stream_split=True,data_page_version=version,compression=codec,row_group_size=rows,
                   write_batch_size=256,data_page_size=65536)
    f=pq.ParquetFile(a)
    assert all('BYTE_STREAM_SPLIT' in f.metadata.row_group(0).column(j).encodings for j in range(bss.num_columns))
    for j,k in enumerate(bss.column_names):
        # Exact Arrow values on non-null cells, including floating payload bits.
        def strip(ch):
            if ch.null_count:
                import pyarrow.compute as pc
                ch=pc.drop_null(ch)
            w=ch.type.byte_width
            return bytes(ch.buffers()[1])[w*ch.offset:w*(ch.offset+len(ch))]
        assert b''.join(strip(c) for c in f.read(columns=[k])[k].chunks)==strip(bss[k].chunk(0)),k
for scheme,v,codec in [('dict','1.0','NONE'),('dict','2.0','SNAPPY'),('plain','2.0','LZ4'),('rle','2.0','SNAPPY')]:
    a=dst/f'{scheme}-{v}-{codec}.parquet'
    e={'b':'RLE','id':'DELTA_BINARY_PACKED'} if scheme=='rle' else None
    pq.write_table(strings,a,use_dictionary=scheme=='dict',compression=codec,data_page_version=v,row_group_size=20007,
                   column_encoding=e,write_batch_size=256,data_page_size=65536)
    assert pq.read_table(a).equals(strings)
for p in sorted(dst.glob('*.parquet')):
    f=pq.ParquetFile(p); rb=f.metadata.row_group(0)
    print(p.name,p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest(),f.num_row_groups,
          ';'.join(f'{rb.column(j).path_in_schema}:{",".join(rb.column(j).encodings)}' for j in range(rb.num_columns)),sep='\t')
