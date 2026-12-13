"""Digest-arena occupancy, not measured heap or timing. Python 3 stdlib."""
import hashlib,json,sys,tarfile
DOMAIN=b"zeros3/projection/key/v1\x00"+bytes(32)

def upper_layout(keys):
    use={int.from_bytes(hashlib.sha256(DOMAIN+k.encode()).digest()[:2],"big") for k in keys}
    num_leaf=len(use)
    stock=0; banked=0; scalar=0; details=[]
    for level in range(4,-1,-1):
        extent=16**level
        banks=len({i//16 for i in use})
        alloc=extent*32
        stock+=alloc
        if level<3 or num_leaf>=extent//16 or banks>(extent//16)*3//5:
            banked+=alloc
            scalar+=alloc
            kind="dense"
        else:
            banked+=banks*16*32
            scalar+=len(use)*32
            kind="sparse"
        details.append({"level":level,"populated_hashes":len(use),"populated_banks":banks,"banked_type":kind})
        use={i//16 for i in use}
    return {"keys":len(keys),"stock_digest_bytes":stock,"banked_digest_bytes":banked,"scalar_digest_bytes":scalar,"levels":details}

for path in sys.argv[1:]:
    with tarfile.open(path) as t:
        keys=sorted({x.name.split("/",1)[-1] for x in t if x.isfile()})
    for count in sorted({0,12,96,512,2048,len(keys)}):
        if count<=len(keys):
            print(json.dumps({"corpus":path.rsplit("/",1)[-1],**upper_layout(keys[:count])}))
