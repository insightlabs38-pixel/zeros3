#!/usr/bin/env python3
"""Fetch tagged real inputs and generate reference-producer controls (not native encodes)."""
import ctypes as c
import hashlib, pathlib, subprocess, sys
out=pathlib.Path(sys.argv[1]); out.mkdir(parents=True, exist_ok=True)
def call(link,path):
    subprocess.run(["curl","-fLsS","--max-time","25",link,"-o",str(path)],check=True)
def fn(d,name,result,*args):
    f=getattr(d,name);f.restype=result;f.argtypes=args;return f
ce=c.CDLL("libbrotlienc.so.1"); le=c.CDLL("liblz4.so.1"); de=c.CDLL("libbrotlidec.so.1")
P,I,U,S=c.c_void_p,c.c_int,c.c_uint32,c.c_size_t
bv=fn(ce,"BrotliEncoderVersion",U)
bc=fn(ce,"BrotliEncoderCompress",I,I,I,I,S,P,c.POINTER(S),P)
bd=fn(de,"BrotliDecoderDecompress",I,S,P,c.POINTER(S),P)
lv=fn(le,"LZ4_versionNumber",I)
lf=fn(le,"LZ4_compress_fast",I,P,P,I,I,I)
lh=fn(le,"LZ4_compress_HC",I,P,P,I,I,I)
lzfb=fn(le,"LZ4F_compressFrameBound",S,S,P)
lzff=fn(le,"LZ4F_compressFrame",S,P,S,P,S,P)
lzerr=fn(le,"LZ4F_isError",U,S)
class Frame(c.Structure):
    _fields_=[("blockSizeID",I),("blockMode",I),("contentChecksumFlag",I),("frameType",I),
              ("contentSize",c.c_ulonglong),("dictID",U),("blockChecksumFlag",I)]
class Pref(c.Structure):
    _fields_=[("frameInfo",Frame),("compressionLevel",I),("autoFlush",U),("favorDecSpeed",U),("reserved",U*3)]

print("producer libbrotli=0x%x liblz4=%d"%(bv(),lv()))
base="https://raw.githubusercontent.com/"
catalog={
 "shakespeare":"google/brotli/v1.2.0/tests/testdata/asyoulik.txt",
 "typescript":"microsoft/TypeScript/v5.7.3/src/compiler/scanner.ts",
 "jquery":"jquery/jquery/3.7.1/dist/jquery.min.js",
 "markdown":"commonmark/commonmark-spec/0.31.2/spec.txt",
 "machine":"torvalds/linux/v6.8/arch/x86/kernel/cpu/common.c"
}
def framecases(data,key):
    for mode in [0,1]:
        for block in ([4,5] if len(data)>1<<20 else [4]):
            pref=Pref(Frame(block,mode,1,0,len(data),0,1),0,0,0,(U*3)())
            cap=lzfb(len(data),c.byref(pref)); buf=c.create_string_buffer(cap)
            got=lzff(buf,cap,data,len(data),c.byref(pref)); assert not lzerr(got)
            rel=key+(".ind" if mode==1 else ".link")+".b%d.frame.lz4"%block
            (out/rel).write_bytes(buf.raw[:got])
            yield ("frame",key+".full",rel,"0")
manifest=[]
for key,url in catalog.items():
    path=out/(key+".full")
    if not path.is_file(): call(base+url,path)
    data=path.read_bytes()
    print("body",key,len(data),hashlib.sha256(data).hexdigest(),base+url)
    for size in sorted(set([max(0,min(len(data),8192)),min(len(data),32768),min(len(data),65535),min(len(data),65536),len(data)])):
        name=key+str(size)
        plain=data[:size];(out/(name+".plain")).write_bytes(plain)
        n=len(plain)
        for q in [4,5,7,9,11]:
            w=20; limit=S(n*2+1024); ob=c.create_string_buffer(limit.value)
            assert bc(q,w,0,n,plain,c.byref(limit),ob)
            rel=name+".q%d.br"%q; (out/rel).write_bytes(ob.raw[:limit.value]);manifest.append(("br",name+".plain",rel,str(q)))
        for lv0 in [1,2,127,128,256,4096,10003,10009,10012]:
            cap=n+n//255+32; ob=c.create_string_buffer(cap)
            size2=(lh if lv0>=10000 else lf)(plain,ob,n,cap,lv0%10000)
            assert size2>0
            rel=name+".l%d.lzb"%lv0;(out/rel).write_bytes(ob.raw[:size2]);manifest.append(("lz4",name+".plain",rel,str(lv0)))
    manifest.extend(framecases(data,key))
# Larger source histories without the combinatorial encoder matrix.
for key,url in {"checker":"microsoft/TypeScript/v5.7.3/src/compiler/checker.ts",
                "amalgam":"torvalds/linux/v6.8/drivers/gpu/drm/i915/display/intel_display.c"}.items():
    path=out/(key+".full")
    if not path.is_file(): call(base+url,path)
    data=path.read_bytes()
    print("body",key,len(data),hashlib.sha256(data).hexdigest(),base+url)
    manifest.extend(framecases(data,key))
for key in ["asyoulik.txt","alice29.txt","backward65536","compressed_file","lcet10.txt","random_org_10k.bin","empty"]:
    prefix="google/brotli/v1.2.0/tests/testdata/"
    wire=out/(key+".compressed")
    if not wire.is_file(): call(base+prefix+wire.name,wire)
    w=wire.read_bytes()
    bound=S(16<<20); body=c.create_string_buffer(bound.value)
    assert bd(len(w),w,c.byref(bound),body)==1
    target=out/(key+".reference.plain")
    target.write_bytes(body.raw[:bound.value])
    manifest.append(("br",target.name,wire.name,"0"))
    print("compressed",wire.name,len(w),hashlib.sha256(w).hexdigest(),base+prefix+wire.name)
(out/"manifest.tsv").write_text("".join("\t".join(z)+"\n" for z in manifest))
