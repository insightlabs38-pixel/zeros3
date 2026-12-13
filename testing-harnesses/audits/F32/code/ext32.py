#!/usr/bin/env python3
"""ext32.py MANIFEST...: external storage references per family (measured bytes, not modeled).
For each family: logical bytes; per-object zstd-19 (independent, whole-object); per-object zstd-19 in 256 KiB
frames (independently random-readable); per-object xz -9e; solid xz -9e over all versions concatenated in
manifest order; solid zstd -19 --long=27 over the same concatenation. Also unique-object bytes (exact duplicates once).
Prints one F32EXT line per family with seconds of CPU for each coder."""
import sys, os, lzma, time, hashlib, zstandard as zstd
def cpu(): return time.process_time()
for man in sys.argv[1:]:
    fam=os.path.basename(man)[:-4]
    rows=[l.rstrip('\n').split('\t') for l in open(man) if l.strip() and not l.startswith('#')]
    objs=[open(r[5],'rb').read() for r in rows]
    logical=sum(map(len,objs)); seen=set(); uniq=0
    for o in objs:
        h=hashlib.sha256(o).digest()
        if h not in seen: seen.add(h); uniq+=len(o)
    res={'fam':fam,'objects':len(objs),'logical':logical,'unique':uniq}
    t=cpu(); c=zstd.ZstdCompressor(level=19)
    res['zstd19_obj']=sum(len(c.compress(o)) for o in objs); res['zstd19_obj_s']=round(cpu()-t,2)
    t=cpu(); F=256<<10
    res['zstd19_256k']=sum(len(c.compress(o[i:i+F])) for o in objs for i in range(0,max(len(o),1),F)); res['zstd19_256k_s']=round(cpu()-t,2)
    t=cpu(); res['xz9e_obj']=sum(len(lzma.compress(o,preset=9|lzma.PRESET_EXTREME)) for o in objs); res['xz9e_obj_s']=round(cpu()-t,2)
    cat=b''.join(objs)
    t=cpu(); res['xz9e_solid']=len(lzma.compress(cat,format=lzma.FORMAT_XZ,filters=[{'id':lzma.FILTER_LZMA2,'preset':9|lzma.PRESET_EXTREME,'dict_size':192<<20}])); res['xz9e_solid_s']=round(cpu()-t,2)
    t=cpu(); cl=zstd.ZstdCompressor(compression_params=zstd.ZstdCompressionParameters.from_level(19,window_log=27,enable_ldm=True))
    res['zstd19_long_solid']=len(cl.compress(cat)); res['zstd19_long_solid_s']=round(cpu()-t,2)
    print('F32EXT\t'+'\t'.join(f'{k}={v}' for k,v in res.items()),flush=True)
