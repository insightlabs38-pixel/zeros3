# External labelled references (lab only): per-file and solid (concatenated in version order) xz -9e and zstd -19 --long.
import sys, lzma, zstandard, csv, os
def rows(tsv):
    r=[l.rstrip('\n').split('\t') for l in open(tsv) if l.strip()]
    r.sort(key=lambda x:(int(x[1]),x[0]))
    return r
for tsv in sys.argv[1:]:
    fam=os.path.basename(tsv)[:-4]
    rs=rows(tsv); last={}; blobs=[]
    for k,vi,vn,sha,size,path in rs:
        b=open(path,'rb').read()
        if last.get(k)==b: continue
        last[k]=b; blobs.append(b)
    logical=sum(map(len,blobs))
    xzf=sum(len(lzma.compress(b,preset=9|lzma.PRESET_EXTREME)) for b in blobs)
    zc=zstandard.ZstdCompressor(level=19)
    zf=sum(len(zc.compress(b)) for b in blobs)
    solid=b''.join(blobs)
    xzs=len(lzma.compress(solid,format=lzma.FORMAT_XZ,filters=[{'id':lzma.FILTER_LZMA2,'preset':9|lzma.PRESET_EXTREME,'dict_size':max(1<<20,min(1<<30,len(solid)))}]))
    zl=zstandard.ZstdCompressor(level=19,compression_params=zstandard.ZstdCompressionParameters.from_level(19,window_log=min(31,max(20,len(solid).bit_length()))))
    zs=len(zl.compress(solid))
    print(f"F38EXT\t{fam}\tversions={len(blobs)}\tlogical={logical}\txz_file={xzf}\tzstd19_file={zf}\txz_solid={xzs}\tzstd19long_solid={zs}",flush=True)
