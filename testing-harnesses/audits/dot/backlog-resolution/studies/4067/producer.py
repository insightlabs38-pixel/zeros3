import pathlib,sys,json,hashlib,collections,importlib.util
import pyorc,pyarrow as pa,pyarrow.parquet as pq,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,p):s=importlib.util.spec_from_file_location(name,p);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
lz=load('compact4058',base/'4058/experiment.py');sn=load('snappy4065',base/'4065/experiment.py');j=lz.j

def main(root):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);rawdir=root/'raw';norm=root/'norm';rawdir.mkdir(exist_ok=True);norm.mkdir(exist_ok=True);t=pq.read_table(base/'3947/out/observations-derived.parquet');names=t.column_names;schema='struct<'+','.join(f'{n}:'+('float'if pa.types.is_float32(t.schema.field(n).type)else 'double')for n in names)+'>';windows=[(0,50000),(25000,50000),(0,75000)];rawFiles=[];normFiles=[];columnViews={}
 def rec(p):b=p.read_bytes();return {'path':str(p.relative_to(root)),'bytes':len(b),'sha':hashlib.sha256(b).hexdigest()}
 for wi,(start,count)in enumerate(windows):
  table=t.slice(start,count);rows=[tuple(v[n]for n in names)for v in table.to_pylist()]
  for codec,kind in [('raw',pyorc.CompressionKind.NONE),('snappy',pyorc.CompressionKind.SNAPPY),('lz4',pyorc.CompressionKind.LZ4)]:
   path=rawdir/f'{wi}-{codec}.orc'
   with path.open('wb')as fd:
    with pyorc.Writer(fd,schema,row_index_stride=4096,compression=kind,compression_strategy=pyorc.CompressionStrategy.COMPRESSION,compression_block_size=65536,stripe_size=262144)as writer:writer.writerows(rows)
   assert orc.ORCFile(path).read().equals(table)
   with path.open('rb')as fd:assert list(pyorc.Reader(fd))==rows
   raw=path.read_bytes();info=j.inspect(path);actual=info['compression'];ranges=[];current=collections.defaultdict(bytearray)
   for st in info['stripes']:
    for k,c,off,n,*_ in st['streams']:
     if k!=1 or c==0 or n==0:continue
     if actual==4:plain,blocks=lz.parse_blocks(raw[off:off+n],info['compressionBlock'])
     else:plain,blocks=sn.blocks(raw[off:off+n],actual,info['compressionBlock'])
     offLogical=len(current[c]);current[c].extend(plain);desc=(lz.encode_stream if actual==4 else sn.encode)(c,offLogical,blocks);ranges.append((off,n,desc))
   if wi in columnViews:assert columnViews[wi]=={k:bytes(v)for k,v in current.items()}
   else:
    columnViews[wi]={k:bytes(v)for k,v in current.items()}
    for c,v in sorted(current.items()):p=norm/f'window-{wi}-col-{c}.bin';p.write_bytes(v);normFiles.append(rec(p))
   restored=bytearray();p=0;mp=bytearray(b'ORCNR2\0'+bytes([actual])+lz.varint(len(ranges)))
   for off,n,desc in sorted(ranges):
    assert off>=p;gap=raw[p:off];mp.extend(lz.varint(len(gap))+gap+lz.varint(len(desc))+desc);restored.extend(gap);q=(lz.decode_stream if actual==4 else sn.stream)(desc,columnViews[wi]);assert q==raw[off:off+n];restored.extend(q);p=off+n
   gap=raw[p:];mp.extend(lz.varint(len(gap))+gap);restored.extend(gap);assert bytes(restored)==raw;mapPath=norm/f'{wi}-{codec}.nr';mapPath.write_bytes(mp);n=rec(path);n['window']=wi;n['codec']=codec;rawFiles.append(n);normFiles.append(rec(mapPath))
 print(json.dumps({'windows':windows,'rawFiles':rawFiles,'normalizedFiles':normFiles},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
