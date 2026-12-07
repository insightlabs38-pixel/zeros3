#!/usr/bin/env python3
"""Reversible storage-only AArch64 diagnostic, not an ELF rewriter/loader."""
from collections import Counter
import hashlib
from pathlib import Path
import random
import struct
import sys
import zlib

def sections(raw):
    assert raw[:6]==b"\x7fELF\2\1"
    mach=struct.unpack_from("<H",raw,18)[0]
    shoff=struct.unpack_from("<Q",raw,40)[0]
    es,n,ns=struct.unpack_from("<HHH",raw,58)
    assert es==64
    all=[struct.unpack_from("<IIQQQQIIQQ",raw,shoff+i*es) for i in range(n)]
    names=raw[all[ns][4]:all[ns][4]+all[ns][5]]
    return mach,all,{names[x[0]:names.index(b"\0",x[0])]:i for i,x in enumerate(all)}

def inspect(raw):
    mach,all,keys=sections(raw)
    textid=keys[b".text"]; sym=all[keys[b".symtab"]]; st=all[sym[6]]
    names=raw[st[4]:st[4]+st[5]]
    text=all[textid]
    tags=[]
    for i in range(sym[4],sym[4]+sym[5],24):
        n,info,_,idx,v,_=struct.unpack_from("<IBBHQQ",raw,i)
        if info&15==2 and idx==textid and v:
            name=names[n:names.index(b"\0",n)]
            # 26-bit stable name identifier; drop all collisions within a version.
            tag=int.from_bytes(hashlib.sha256(name).digest()[:4],"little")&0x3ffffff
            tags.append((tag,v))
    counts=Counter(k for k,v in set(tags))
    by_addr={}
    for k,v in sorted(set(tags)):
        if counts[k]==1:by_addr.setdefault(v,k)
    return raw,mach,text[3],text[4],text[5],by_addr,sym[5]+st[5]

def load(path):
    return inspect(path.read_bytes())

def varint(x, out):
    while x>127:
        out.append((x&127)|128);x>>=7
    out.append(x)

def normalized(meta):
    raw,arch,va,off,size,by,symbol_bytes=meta
    assert arch==183
    out=bytearray(raw)
    used={}
    sites=[]
    for i in range(0,size&~3,4):
        w=struct.unpack_from("<I",raw,off+i)[0]
        if w>>26 not in (5,37):
            continue
        imm=w&0x3ffffff
        shift=(imm^0x2000000)-0x2000000
        tag=by.get(va+i+shift*4)
        if tag is None:continue
        sites.append(i)
        used[tag]=va+i+shift*4
        struct.pack_into("<I",out,off+i,(w&0xfc000000)|tag)
    # Explicit restore metadata: sorted IDs with full VA, ascending positions with deltas.
    side=bytearray()
    varint(len(used),side)
    for k,p in sorted(used.items()):side.extend(struct.pack("<IQ",k,p))
    varint(len(sites),side)
    old=0
    for i in sites:varint(i-old,side);old=i
    # Verify all bytes, including those not changed or interpreted.
    exact=bytearray(out)
    for i in sites:
        w=struct.unpack_from("<I",out,off+i)[0]
        disp=(used[w&0x3ffffff]-va-i)//4
        struct.pack_into("<I",exact,off+i,(w&0xfc000000)|(disp&0x3ffffff))
    assert exact==raw
    # The unstripped canonical image still has its untouched ELF symbol
    # tables. A thinner recipe can derive identity->VA from those tables,
    # trading range-read work for persistent bytes. Validate that version too.
    thin_side=bytearray()
    varint(len(sites),thin_side)
    old=0
    for i in sites:varint(i-old,thin_side);old=i

    def decode_varint(data,pos):
        val=0;shift=0
        while True:
            c=data[pos];pos+=1
            val|=(c&127)<<shift
            if c<128:return val,pos
            shift+=7
    canonical=bytes(out)
    _,_,_,_,_,inverse_by,_=inspect(canonical)
    inverse={tag:address for address,tag in inverse_by.items()}
    assert all(inverse[k]==v for k,v in used.items())
    thin=bytearray(out); at=0
    count,p=decode_varint(thin_side,0)
    for idx in range(count):
        delta,p=decode_varint(thin_side,p);at+=delta
        w=struct.unpack_from("<I",thin,off+at)[0]
        disp=(inverse[w&0x3ffffff]-va-at)//4
        struct.pack_into("<I",thin,off+at,(w&0xfc000000)|(disp&0x3ffffff))
    assert p==len(thin_side) and thin==raw
    return canonical,side,thin_side,len(sites),len(used),symbol_bytes

def chunks(data, average):
    keys=[];lo=0;h=0; m=average-1
    for i,b in enumerate(data):
        h=((h<<1)+((b+1)*0x9e3779b97f4a7c15))&0xffffffffffffffff
        n=i+1-lo
        if n>=average//4 and (not h&m or n>=average*4):
            q=data[lo:i+1];keys.append((hashlib.sha256(q).digest(),q));lo=i+1;h=0
    if lo<len(data):
        q=data[lo:];keys.append((hashlib.sha256(q).digest(),q))
    return keys

def novel(a,b,n):
    known={h for h,q in chunks(a,n)}
    literals=b"".join(q for h,q in chunks(b,n) if h not in known)
    return len(literals),len(zlib.compress(literals,6))

def main():
    base=Path(sys.argv[1])
    print("rev\tbytes\tcode_bytes\tsites\tused_symbols\tside_bytes\tcompressed_side_bytes\tthin_side_bytes\tcompressed_thin_bytes\tsymbol_table_bytes\tsha256")
    all=[]
    for rev in range(3):
        row=load(base/f"r{rev}"/"fixture-arm64")
        canon,side,thin,sites,used,sym=normalized(row)
        print(rev,len(row[0]),row[4],sites,used,len(side),len(zlib.compress(side,6)),len(thin),len(zlib.compress(thin,6)),sym,
              hashlib.sha256(row[0]).hexdigest(),sep="\t")
        all.append((row,canon,len(zlib.compress(side,6)),len(zlib.compress(thin,6))))
    print("pair\tscope\tavg\traw_novel\tnorm_novel\traw_compressed\tnorm_compressed\tnorm_plus_side\tnorm_plus_thin")
    for x,y in ((0,1),(1,2),(0,2)):
       a,ac,sa,ta=all[x]; b,bc,sb,tb=all[y]
       for scope in ("full","text"):
          if scope=="full":r,t,rx,tx=a[0],b[0],ac,bc
          else:
             r,t=a[0][a[3]:a[3]+a[4]],b[0][b[3]:b[3]+b[4]]
             rx,tx=ac[a[3]:a[3]+a[4]],bc[b[3]:b[3]+b[4]]
          for n in (4<<10,16<<10,64<<10):
             ra,rb=novel(r,t,n);ca,cb=novel(rx,tx,n)
             print(f"{x}-{y}",scope,n,ra,ca,rb,cb,cb+sb,cb+tb,sep="\t")

if __name__=="__main__":main()
