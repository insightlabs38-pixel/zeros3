# bound.py DUMPDIR CORPUSDIR FAMILY...: native bytes against what joint coding of the deltas' literals and of the whole family could reach
import json,lzma,sys,glob,os
D,C=sys.argv[1:3]
F=[{"id":lzma.FILTER_LZMA2,"preset":6,"dict_size":1<<28}]
xz=lambda b: len(lzma.compress(b,format=lzma.FORMAT_RAW,filters=F)) if b else 0
print("family versions cdc_kB delta_kB rec_kB | lit_raw sep_xz joint_xz ratio | ops_txt sep joint | solid_xz whole family")
for f in sys.argv[3:]:
    rows=[json.loads(l) for l in open(f"{D}/{f}/index.jsonl")]
    pins=sum(r["phys"] for r in rows if r["form"] in("cdc",0,1) and not r.get("lit"))
    dl=[r for r in rows if "lit" in r]
    L=[open(f"{D}/{f}/{r['sha']}.lit","rb").read() for r in dl]
    def bin_(p):
        import struct
        out=bytearray()
        for l in open(p):
            t,n,b,o=map(int,l.split()); out+=struct.pack("<IIbI",0,n,b,o&0xffffffff)
        return bytes(out)
    O=[bin_(f"{D}/{f}/{r['sha']}.ops") for r in dl]
    ps=sorted(glob.glob(f"{C}/*/{f}/*")); solid=xz(b"".join(open(p,"rb").read() for p in ps)) if sum(map(os.path.getsize,ps))<7e7 else 0
    s,j=sum(map(xz,L)),xz(b"".join(L)); so,jo=sum(map(xz,O)),xz(b"".join(O))
    print(f"{f:16} {len(ps):3} {pins/1e3:8.1f} {sum(r['phys'] for r in dl)/1e3:8.1f} {sum(r.get('rec',0) for r in rows)/1e3:6.1f} | {sum(map(len,L))/1e3:8.1f} {s/1e3:7.1f} {j/1e3:7.1f} {j/max(s,1):.2f} | {so/1e3:7.1f} {jo/1e3:7.1f} | {solid/1e3:8.1f}")
    if 0: print("    ",[ (r["key"][-2:] if r["key"] else "GHOST", r["depth"], round(r["phys"]/1e3,1), r["ops"], r["lit"]//1000, [next((q["key"][-2:] for q in rows if q["sha"]==b and q["key"]),"?") for b in r["bases"]]) for r in sorted(dl,key=lambda r:r["key"])])
