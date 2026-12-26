"""Bounded reader for a regular sparse GPT image; never scan logical gaps."""
import hashlib,os,struct,sys,uuid,zlib
path,sector,sha1,sha2=sys.argv[1:];sector=int(sector)
f=open(path,"rb");size=os.fstat(f.fileno()).st_size;total=size//sector
def rd(off,n):
 f.seek(off);b=f.read(n);assert len(b)==n;return b
def sha(b):return hashlib.sha256(b).hexdigest()
mbr=rd(0,sector);assert mbr[510:512]==b"\x55\xaa" and mbr[450]==0xee and struct.unpack_from("<II",mbr,454)==(1,min(total-1,0xffffffff))
def header(lba):
 raw=rd(lba*sector,sector)
 sig,rev,n,crc,reserved,self_lba,other,first,last,guid,arr,count,rec,arrcrc=struct.unpack_from("<8sIIIIQQQQ16sQIII",raw)
 assert sig==b"EFI PART" and rev==0x10000 and n==92 and reserved==0 and self_lba==lba and count==128 and rec==128
 chk=bytearray(raw[:n]);chk[16:20]=b"\0"*4;assert zlib.crc32(chk)==crc
 rows=rd(arr*sector,count*rec);assert zlib.crc32(rows)==arrcrc
 return other,first,last,guid,arr,rows
a,b=header(1),header(total-1)
assert a[0]==total-1 and b[0]==1 and a[1:4]==b[1:4] and a[5]==b[5]
assert a[4]==2 and b[4]==total-1-16384//sector
for i,(start,expected,name) in enumerate([(1<<20,sha1,"early"),(size-(2<<20),sha2,"late")]):
 typ,ident,lo,hi,attrs,rawname=struct.unpack_from("<16s16sQQQ72s",a[5],i*128)
 assert uuid.UUID(bytes_le=typ)==uuid.UUID("0fc63daf-8483-4772-8e79-3d69d8477de4") and uuid.UUID(bytes_le=ident).int and attrs==0
 assert lo*sector==start and (hi+1)*sector==start+(128<<10) and rawname.decode("utf-16-le").rstrip("\0")==name
 assert sha(rd(start,128<<10))==expected
assert not any(a[5][256:]) and not any(rd(size//2,4096))
print(f"sector={sector}, size={size}, reciprocal headers/CRCs and both complete partition bodies exact")
